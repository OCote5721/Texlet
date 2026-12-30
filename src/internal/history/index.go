package history

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"texlet.local/app/internal/formulaid"
)

const (
	maxPDF   = 2 << 20
	maxPNG   = 1 << 20
	maxIndex = 128 << 20
)

// Asset identifiers are generated locally. The index never holds image bytes
// or filesystem paths. Array order is the recency order, independent of clocks.
type indexRow struct {
	Name string `json:"name,omitempty"`

	ID       string  `json:"id"`
	Formula  Formula `json:"formula"`
	Folder   string  `json:"folder,omitempty"`
	Used     int64   `json:"used"`
	Baseline float64 `json:"baseline,omitempty"`
	Outlined bool    `json:"outlined,omitempty"`
	PNG      string  `json:"png,omitempty"`
	PDF      string  `json:"pdf,omitempty"`
}

type diskIndex struct {
	Version int        `json:"version"`
	Rows    []indexRow `json:"rows"`
	Skipped int        `json:"skipped,omitempty"`
}

func readLimited(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errDamaged
	}
	return data, nil
}

func atomicWrite(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".pending-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func (s *Store) path(id string, pdf bool) string {
	if pdf {
		return filepath.Join(s.dir, "artifacts", id+".pdf")
	}
	return filepath.Join(s.dir, "previews", id+".png")
}

func (s *Store) asset(id string, pdf bool) []byte {
	if !formulaid.Valid(id) {
		return nil
	}
	limit := maxPNG
	if pdf {
		limit = maxPDF
	}
	data, err := readLimited(s.path(id, pdf), int64(limit))
	if err != nil || (pdf && !bytes.HasPrefix(data, []byte("%PDF-"))) {
		return nil
	}
	return data
}

func (s *Store) split(e Entry, old indexRow) (indexRow, error) {
	r := indexRow{Name: old.Name, ID: e.ID, Formula: e.Formula, Folder: e.Folder, Used: e.Used, Baseline: e.Baseline}
	if !formulaid.Valid(r.ID) || !r.Formula.valid() || r.Used <= 0 || time.UnixMilli(r.Used).Year() > 9999 {
		return r, errDamaged
	}
	var preview []byte
	if e.Preview != "" {
		data, err := base64.StdEncoding.DecodeString(e.Preview)
		if err != nil || len(data) > maxPNG {
			return r, errDamaged
		}
		preview = data
		r.PNG = formulaid.New()
		if err = atomicWrite(s.path(r.PNG, false), data); err != nil {
			return r, err
		}
	}
	if len(e.PDF) > 0 && len(e.PDF) <= maxPDF && bytes.HasPrefix(e.PDF, []byte("%PDF-")) {
		r.PDF, r.Outlined = formulaid.New(), e.Outlined
		if err := atomicWrite(s.path(r.PDF, true), e.PDF); err != nil {
			if r.PNG != "" {
				os.Remove(s.path(r.PNG, false))
			}
			return r, err
		}
	} else if old.PDF != "" && (e.Preview == "" || bytes.Equal(s.asset(old.PNG, false), preview)) {
		r.PDF, r.Outlined, r.Baseline = old.PDF, old.Outlined, old.Baseline
	}
	if r.PNG == "" && len(e.PDF) == 0 {
		r.PNG = old.PNG
	}
	return r, nil
}

func (s *Store) readIndex(name string) (diskIndex, error) {
	var idx diskIndex
	b, err := readLimited(filepath.Join(s.dir, name), maxIndex)
	if err != nil {
		return idx, err
	}
	if json.Unmarshal(b, &idx) != nil || idx.Rows == nil {
		return idx, errDamaged
	}
	if idx.Version != 1 {
		return idx, errors.New("历史或收藏索引版本不受支持")
	}
	seen := map[string]bool{}
	for _, r := range idx.Rows {
		if !formulaid.Valid(r.ID) || seen[r.ID] || !r.Formula.valid() || r.Used <= 0 ||
			(r.PNG != "" && !formulaid.Valid(r.PNG)) || (r.PDF != "" && !formulaid.Valid(r.PDF)) {
			return idx, errDamaged
		}
		seen[r.ID] = true
	}
	return idx, nil
}

func (s *Store) load() error {
	if s.loaded {
		return nil
	}
	idx, err := s.readIndex("index.json")
	if errors.Is(err, os.ErrNotExist) || errors.Is(err, errDamaged) {
		backup, e := s.readIndex("index.bak")
		switch {
		case e == nil:
			idx = backup
			b, _ := json.Marshal(idx)
			if err = atomicWrite(filepath.Join(s.dir, "index.json"), b); err != nil {
				return err
			}
		case errors.Is(e, os.ErrNotExist) && errors.Is(err, os.ErrNotExist):
			idx = diskIndex{Version: 1, Rows: []indexRow{}}
		default:
			return errors.Join(err, e)
		}
	} else if err != nil {
		return err
	}
	s.rows, s.skipped = idx.Rows, idx.Skipped
	if err = s.migrate(); err != nil {
		return err
	}
	s.loaded = true
	return nil
}

// Write new attachments before publishing the index. Only retire old assets
// once both the primary and recovery copy point to the new set.
func (s *Store) commit(rows []indexRow) error {
	// New files have fresh IDs. If publication fails, only those files can
	// be removed. An existing snapshot may still refer to the old files.
	published := false
	defer func() {
		if !published {
			releaseUnused(s, rows, s.rows)
		}
	}()
	b, err := json.Marshal(diskIndex{Version: 1, Rows: rows, Skipped: s.skipped})
	if err != nil {
		return err
	}
	if len(b) > maxIndex {
		return errors.New("公式索引超过 128 MiB")
	}
	// Stage the second copy before changing the live index. Insufficient
	// disk space must not turn a failed save into a visible edit.
	backup := filepath.Join(s.dir, "index.bak")
	pending := filepath.Join(s.dir, ".index-backup.pending")
	if err = atomicWrite(pending, b); err != nil {
		return err
	}
	defer os.Remove(pending)
	if err = atomicWrite(filepath.Join(s.dir, "index.json"), b); err != nil {
		return err
	}
	published = true
	old := s.rows
	s.rows = rows
	if err = os.Rename(pending, backup); err != nil {
		return errors.Join(errors.New("已保存索引，但未能更新备份"), err)
	}
	releaseUnused(s, old, rows)
	return nil
}

func releaseUnused(s *Store, from, keep []indexRow) {
	refs := map[string]bool{"": true}
	for _, r := range keep {
		refs[r.PNG], refs[r.PDF] = true, true
	}
	for _, r := range from {
		if !refs[r.PNG] {
			os.Remove(s.path(r.PNG, false))
		}
		if !refs[r.PDF] {
			os.Remove(s.path(r.PDF, true))
		}
	}
}

// Build 28 stored one complete JSON per ID. Keep those files intact until
// both indexes exist, then archive them outside the active namespace.
func (s *Store) migrate() error {
	files, err := os.ReadDir(s.dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var names []string
	for _, file := range files {
		id, ok := strings.CutSuffix(file.Name(), ".json")
		if ok && formulaid.Valid(id) && file.Type().IsRegular() {
			names = append(names, file.Name())
		}
	}
	if len(names) == 0 {
		return nil
	}
	backup := filepath.Join(s.dir, "backup-build28")
	if err = os.MkdirAll(backup, 0700); err != nil {
		return err
	}
	rows := slices.Clone(s.rows)
	var created []indexRow
	defer func() {
		if len(created) > 0 {
			releaseUnused(s, created, s.rows)
		}
	}()
	seen := map[string]bool{}
	for _, r := range rows {
		seen[r.ID] = true
	}
	for _, name := range names {
		id := strings.TrimSuffix(name, ".json")
		if seen[id] {
			continue
		}
		data, e := readLimited(filepath.Join(s.dir, name), 10<<20)
		if e != nil && !errors.Is(e, errDamaged) {
			return e
		}
		var entry Entry
		if e != nil || json.Unmarshal(data, &entry) != nil || entry.ID != id {
			s.skipped++
			continue
		}
		entry.Formula.Color = strings.ToLower(entry.Formula.Color)
		r, e := s.split(entry, indexRow{})
		if errors.Is(e, errDamaged) {
			s.skipped++
			continue
		}
		if e != nil {
			return e
		}
		rows = append(rows, r)
		created = append(created, r)
	}
	slices.SortStableFunc(rows, func(a, b indexRow) int {
		if a.Used > b.Used {
			return -1
		}
		if a.Used < b.Used {
			return 1
		}
		return strings.Compare(a.ID, b.ID)
	})
	all := rows
	if s.library {
		rows = make([]indexRow, 0, len(all))
		keys := map[Formula]int{}
		for _, r := range all {
			key := s.key(r.Formula)
			if i, ok := keys[key]; ok {
				dest := &rows[i]
				if dest.Folder == "" {
					dest.Folder = r.Folder
				}
				if dest.PDF == "" && r.PDF != "" {
					dest.PDF, dest.Outlined = r.PDF, r.Outlined
				}
				if dest.PNG == "" {
					dest.PNG = r.PNG
				}
				continue
			}
			keys[key] = len(rows)
			rows = append(rows, r)
		}
	}
	if err = s.commit(rows); err != nil {
		return err
	}
	for _, name := range names {
		path := filepath.Join(backup, name)
		if _, err = os.Lstat(path); err == nil {
			path = filepath.Join(backup, formulaid.New()+"-"+name)
		}
		if err = os.Rename(filepath.Join(s.dir, name), path); err != nil {
			return err
		}
	}
	return nil
}

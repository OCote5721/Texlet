// Package history stores editable snapshots, never executable paths or PDF jobs.
package history

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"texlet.local/app/internal/formulaid"
)

type Formula struct {
	FormulaID string  `json:"formulaID"`
	Body      string  `json:"body"`
	Preamble  string  `json:"preamble"`
	Mode      string  `json:"mode"`
	Size      float64 `json:"size"`
	Color     string  `json:"color"`
}

var colorPattern = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

func (f Formula) valid() bool {
	switch f.Mode {
	case "Display", "Inline", "Align", "Text", "Auto":
		return formulaid.Valid(f.FormulaID) && f.Body != "" && f.Size >= 1 && f.Size <= 512 && colorPattern.MatchString(f.Color)
	}
	return false
}

// Only locally compiled pages may supply a reusable PDF. Imported originals
// continue to store their trusted raster preview or just their source.
type Snapshot struct {
	PDF      []byte `json:"pdf,omitempty"`
	Outlined bool   `json:"outlined,omitempty"`
}

type Entry struct {
	Snapshot
	Folder  string  `json:"folder,omitempty"`
	ID      string  `json:"id"`
	Used    int64   `json:"used"`
	Formula Formula `json:"formula"`
	Preview string  `json:"preview"`
}

type Item struct {
	Folder    string  `json:"folder,omitempty"`
	Vector    bool    `json:"vector,omitempty"`
	ID        string  `json:"id"`
	FormulaID string  `json:"formulaID"`
	Used      int64   `json:"used"`
	Body      string  `json:"body"`
	Mode      string  `json:"mode"`
	Size      float64 `json:"size"`
	Color     string  `json:"color"`
	Preview   string  `json:"preview"`
	Count     int     `json:"count"`
}

type Page struct {
	Folders []string `json:"folders,omitempty"`
	Items   []Item   `json:"items"`
	Total   int      `json:"total"`
	Skipped int      `json:"skipped"`
}

// Only the index stays in memory. Thumbnails and full preambles are read on demand.
type indexRow struct {
	id, group, body, folder string
	used                    int64
}

type Store struct {
	mu      sync.Mutex
	dir     string
	loaded  bool
	rows    []indexRow
	skipped int
}

func New(profile string) *Store { return &Store{dir: filepath.Join(profile, "history")} }

const maxEntry = 10 << 20

var errDamaged = errors.New("无法读取这条历史记录")
var errMissing = errors.New("该版本不存在或已清除")

func (s *Store) read(id string) (Entry, error) {
	if !formulaid.Valid(id) {
		return Entry{}, errMissing
	}
	f, err := os.Open(filepath.Join(s.dir, id+".json"))
	if err != nil {
		return Entry{}, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxEntry+1))
	var e Entry
	if err != nil || len(data) > maxEntry || json.Unmarshal(data, &e) != nil {
		return Entry{}, errDamaged
	}
	if len(e.PDF) > 2<<20 || (len(e.PDF) > 0 && !bytes.HasPrefix(e.PDF, []byte("%PDF-"))) {
		return Entry{}, errDamaged
	}
	if e.ID != id || !e.Formula.valid() || e.Used <= 0 || time.UnixMilli(e.Used).Year() > 9999 {
		return Entry{}, errDamaged
	}
	return e, nil
}

func index(e Entry) indexRow {
	return indexRow{e.ID, e.Formula.FormulaID, e.Formula.Body, e.Folder, e.Used}
}

func (s *Store) load() error {
	if s.loaded {
		return nil
	}
	files, err := os.ReadDir(s.dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	for _, file := range files {
		id, ok := strings.CutSuffix(file.Name(), ".json")
		if !ok || !formulaid.Valid(id) || !file.Type().IsRegular() {
			continue
		}
		e, err := s.read(id)
		if err != nil {
			s.skipped++
			continue
		}
		s.rows = append(s.rows, index(e))
	}
	slices.SortFunc(s.rows, func(a, b indexRow) int {
		if a.used > b.used {
			return -1
		}
		if a.used < b.used {
			return 1
		}
		return strings.Compare(a.id, b.id)
	})
	s.loaded = true
	return nil
}

func (s *Store) write(e Entry) error {
	data, err := json.Marshal(e)
	if err != nil {
		return err
	}
	if len(data) > maxEntry {
		return errors.New("公式过大，无法保留历史记录")
	}
	if err := os.MkdirAll(s.dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(s.dir, ".version-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(s.dir, e.ID+".json"))
}

// Reusing a snapshot moves it to the top without creating a duplicate.
// Its file name is local and never derived from a document-supplied identifier.
func (s *Store) Record(f Formula, preview string, now time.Time) error {
	return s.Save(f, preview, Snapshot{}, now)
}

func (s *Store) Save(f Formula, preview string, snapshot Snapshot, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !f.valid() {
		return errDamaged
	}
	if err := s.load(); err != nil {
		return err
	}
	f.Color = strings.ToLower(f.Color)
	if len(snapshot.PDF) > 2<<20 || !bytes.HasPrefix(snapshot.PDF, []byte("%PDF-")) {
		snapshot = Snapshot{}
	}
	e := Entry{ID: formulaid.New(), Used: now.UnixMilli(), Formula: f, Preview: preview, Snapshot: snapshot}
	if len(s.rows) > 0 {
		e.Used = max(e.Used, s.rows[0].used+1)
	}
	duplicate := -1
	for i, r := range s.rows {
		if r.group != f.FormulaID || r.body != f.Body {
			continue
		}
		existing, err := s.read(r.id)
		if err != nil {
			return err
		}
		if existing.Formula == f {
			duplicate = i
			e.ID = r.id
			e.Folder = existing.Folder
			if len(e.PDF) == 0 && e.Preview == existing.Preview {
				e.Snapshot = existing.Snapshot
			}
			break
		}
	}
	if err := s.write(e); err != nil {
		return err
	}
	if duplicate >= 0 {
		s.rows = slices.Delete(s.rows, duplicate, duplicate+1)
	}
	s.rows = slices.Insert(s.rows, 0, index(e))
	return nil
}

func (s *Store) Get(id string) (Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.load(); err != nil {
		return Entry{}, err
	}
	for _, r := range s.rows {
		if r.id == id {
			return s.read(id)
		}
	}
	return Entry{}, errMissing
}

const PageSize = 20

// Search shows each matching group's newest matching version. Opening a group
// reveals all versions, even if only an older body matched the query.
func (s *Store) List(query, group string, offset int) (Page, error) {
	return s.list(query, group, offset, false)
}
func (s *Store) Library(query, folder string, offset int) (Page, error) {
	return s.list(query, folder, offset, true)
}
func (s *Store) list(query, group string, offset int, library bool) (Page, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.load(); err != nil {
		return Page{}, err
	}
	page := Page{Items: []Item{}, Skipped: s.skipped}
	query = strings.ToLower(strings.TrimSpace(query))
	counts := map[string]int{}
	folders := map[string]bool{}
	for _, r := range s.rows {
		counts[r.group]++
		if library && r.folder != "" && !folders[r.folder] {
			folders[r.folder] = true
			page.Folders = append(page.Folders, r.folder)
		}
	}
	slices.Sort(page.Folders)
	seen := map[string]bool{}
	for _, r := range s.rows {
		if library {
			if group != "" && group != r.folder {
				continue
			}
			if query != "" && !strings.Contains(strings.ToLower(r.body+" "+r.folder), query) {
				continue
			}
		} else if group != "" {
			if r.group != group {
				continue
			}
		} else {
			if seen[r.group] || (query != "" && !strings.Contains(strings.ToLower(r.body), query)) {
				continue
			}
			seen[r.group] = true
		}
		page.Total++
		if page.Total <= offset || len(page.Items) >= PageSize {
			continue
		}
		e, err := s.read(r.id)
		if err != nil {
			return Page{}, err
		}
		f := e.Formula
		body := []rune(f.Body)
		if len(body) > 240 {
			body = append(body[:240], '…')
		}
		count := counts[r.group]
		if library {
			count = 1
		}
		page.Items = append(page.Items, Item{Folder: e.Folder, Vector: len(e.PDF) > 0, ID: e.ID, FormulaID: r.group, Used: e.Used, Body: string(body), Mode: f.Mode, Size: f.Size, Color: f.Color, Preview: e.Preview, Count: count})
	}
	return page, nil
}

func (s *Store) remove(match func(indexRow) bool) error {
	if err := s.load(); err != nil {
		return err
	}
	var first error
	s.rows = slices.DeleteFunc(s.rows, func(r indexRow) bool {
		if !match(r) {
			return false
		}
		err := os.Remove(filepath.Join(s.dir, r.id+".json"))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			if first == nil {
				first = err
			}
			return false
		}
		return true
	})
	return first
}

func (s *Store) Prune(days int, now time.Time) error {
	if days <= 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cutoff := now.AddDate(0, 0, -days).UnixMilli()
	return s.remove(func(r indexRow) bool { return r.used < cutoff })
}

func (s *Store) Delete(id string, group bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !formulaid.Valid(id) {
		return errMissing
	}
	return s.remove(func(r indexRow) bool {
		if group {
			return r.group == id
		}
		return r.id == id
	})
}

func (s *Store) Clear() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Include corrupt entries when explicitly clearing history, never unrelated files.
	files, err := os.ReadDir(s.dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	s.loaded = false
	s.rows = nil
	s.skipped = 0
	for _, file := range files {
		id, ok := strings.CutSuffix(file.Name(), ".json")
		if !ok || !formulaid.Valid(id) || !file.Type().IsRegular() {
			continue
		}
		if err := os.Remove(filepath.Join(s.dir, file.Name())); err != nil {
			return err
		}
	}
	return nil
}

// Library entries live outside the history retention and cleanup directory.
// Folder names are labels, never filesystem paths.
func NewLibrary(profile string) *Store { return &Store{dir: filepath.Join(profile, "library")} }

func (s *Store) Move(id, folder string) error {
	folder = strings.TrimSpace(folder)
	if len([]rune(folder)) > 48 || strings.ContainsAny(folder, "\r\n\x00") {
		return errors.New("文件夹名称最多 48 个字符")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.load(); err != nil {
		return err
	}
	for i, r := range s.rows {
		if r.id != id {
			continue
		}
		e, err := s.read(id)
		if err != nil {
			return err
		}
		e.Folder = folder
		if err = s.write(e); err != nil {
			return err
		}
		s.rows[i].folder = folder
		return nil
	}
	return errMissing
}

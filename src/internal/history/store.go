// Package history stores editable snapshots, never executable paths or PDF jobs.
package history

import (
	"encoding/base64"
	"errors"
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
	Baseline float64 `json:"baseline,omitempty"`
	PDF      []byte  `json:"pdf,omitempty"`
	Outlined bool    `json:"outlined,omitempty"`
}

type Entry struct {
	MissingPDF, MissingPNG bool `json:"-"`
	Snapshot
	Folder  string  `json:"folder,omitempty"`
	ID      string  `json:"id"`
	Used    int64   `json:"used"`
	Formula Formula `json:"formula"`
	Preview string  `json:"preview"`
}

type Item struct {
	formula      Formula
	Name         string `json:"name,omitempty"`
	FavoriteID   string `json:"favoriteID,omitempty"`
	Outlined     bool   `json:"outlined,omitempty"`
	Matched      bool   `json:"matched,omitempty"`
	PreambleHint string `json:"preambleHint,omitempty"`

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

type Store struct {
	mu              sync.Mutex
	dir             string
	loaded, library bool
	rows            []indexRow
	skipped         int
}

func New(profile string) *Store { return &Store{dir: filepath.Join(profile, "history")} }
func NewLibrary(profile string) *Store {
	return &Store{dir: filepath.Join(profile, "library"), library: true}
}

var errDamaged = errors.New("无法读取这条历史记录")
var errMissing = errors.New("该版本不存在或已清除")

func (s *Store) key(f Formula) Formula {
	f.Color = strings.ToLower(f.Color)
	if s.library {
		f.FormulaID = ""
	}
	return f
}

// Reusing a snapshot moves it to the top without creating a duplicate.
// Its file name is local and never derived from a document-supplied identifier.
func (s *Store) Record(f Formula, preview string, now time.Time) error {
	return s.Save(f, preview, Snapshot{}, now)
}

func (s *Store) Save(f Formula, preview string, snapshot Snapshot, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saveLocked(f, preview, snapshot, now)
}

// AddFavorite does not alter an existing favorite, even across editor IDs.
func (s *Store) AddFavorite(f Formula, preview string, snapshot Snapshot, now time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.load(); err != nil {
		return false, err
	}
	key := s.key(f)
	for _, r := range s.rows {
		if s.key(r.Formula) == key {
			return false, nil
		}
	}
	err := s.saveLocked(f, preview, snapshot, now)
	return err == nil, err
}

func (s *Store) saveLocked(f Formula, preview string, snapshot Snapshot, now time.Time) error {
	if !f.valid() {
		return errDamaged
	}
	if err := s.load(); err != nil {
		return err
	}
	f.Color = strings.ToLower(f.Color)
	e := Entry{ID: formulaid.New(), Used: now.UnixMilli(), Formula: f, Preview: preview, Snapshot: snapshot}
	rows := make([]indexRow, 1, len(s.rows)+1)
	key := s.key(f)
	var old indexRow
	for _, r := range s.rows {
		if s.key(r.Formula) == key {
			old = r
			e.ID, e.Folder = r.ID, r.Folder
			e.Formula.FormulaID = r.Formula.FormulaID
		} else {
			rows = append(rows, r)
		}
	}
	row, err := s.split(e, old)
	if err != nil {
		return err
	}
	rows[0] = row
	return s.commit(rows)
}

// Metadata restores editable fields without loading either attachment.
func (s *Store) Metadata(id string) (Entry, error) { return s.get(id, false) }
func (s *Store) Get(id string) (Entry, error)      { return s.get(id, true) }

func (s *Store) get(id string, attachments bool) (Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.load(); err != nil {
		return Entry{}, err
	}
	for _, r := range s.rows {
		if r.ID != id {
			continue
		}
		e := Entry{ID: r.ID, Formula: r.Formula, Used: r.Used, Folder: r.Folder, Snapshot: Snapshot{Baseline: r.Baseline, Outlined: r.Outlined}}
		if attachments {
			e.PDF = s.asset(r.PDF, true)
			e.Preview = base64.StdEncoding.EncodeToString(s.asset(r.PNG, false))
			e.MissingPDF = r.PDF != "" && len(e.PDF) == 0
			e.MissingPNG = r.PNG != "" && e.Preview == ""
		}
		return e, nil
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
func (s *Store) Unfiled(query string, offset int) (Page, error) {
	return s.list(query, "\x00", offset, true)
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
	var common string
	for _, r := range s.rows {
		counts[r.Formula.FormulaID]++
		if !library && group != "" && r.Formula.FormulaID == group {
			// Skip shared lines so expanded versions show the first changed line.
			source := r.Formula.Preamble
			if counts[group] == 1 {
				common = source
			} else {
				i := 0
				for i < len(common) && i < len(source) && common[i] == source[i] {
					i++
				}
				common = common[:i]
			}
		}
		if library && r.Folder != "" && !folders[r.Folder] {
			folders[r.Folder] = true
			page.Folders = append(page.Folders, r.Folder)
		}
	}
	common = common[:strings.LastIndexByte(common, '\n')+1]
	slices.Sort(page.Folders)
	seen := map[string]bool{}
	for _, r := range s.rows {
		match := query == "" || strings.Contains(strings.ToLower(r.Formula.Body), query) ||
			strings.Contains(strings.ToLower(r.Formula.Preamble), query) ||
			(library && (strings.Contains(strings.ToLower(r.Name), query) || strings.Contains(strings.ToLower(r.Folder), query)))
		if library {
			if !match || (group == "\x00" && r.Folder != "") || (group != "" && group != "\x00" && group != r.Folder) {
				continue
			}
		} else if group != "" {
			if r.Formula.FormulaID != group {
				continue
			}
		} else {
			if seen[r.Formula.FormulaID] || !match {
				continue
			}
			seen[r.Formula.FormulaID] = true
		}
		page.Total++
		if page.Total <= offset || len(page.Items) >= PageSize {
			continue
		}
		preview := base64.StdEncoding.EncodeToString(s.asset(r.PNG, false))
		f := r.Formula
		body := []rune(f.Body)
		if len(body) > 240 {
			body = append(body[:240], '…')
		}
		count := counts[r.Formula.FormulaID]
		if library {
			count = 1
		}
		item := Item{formula: f, Name: r.Name, Folder: r.Folder, Vector: r.PDF != "", Outlined: r.Outlined, Matched: query != "" && match,
			ID: r.ID, FormulaID: f.FormulaID, Used: r.Used, Body: string(body), Mode: f.Mode, Size: f.Size, Color: f.Color, Preview: preview, Count: count}
		if !library && group != "" {
			source := f.Preamble
			if query == "" && source != common {
				source = strings.TrimPrefix(source, common)
			}
			item.PreambleHint = preambleHint(source, query)
		}
		page.Items = append(page.Items, item)
	}
	return page, nil
}

func (s *Store) remove(match func(indexRow) bool) error {
	if err := s.load(); err != nil {
		return err
	}
	rows := slices.DeleteFunc(slices.Clone(s.rows), match)
	if len(rows) == len(s.rows) {
		return nil
	}
	return s.commit(rows)
}

func (s *Store) Prune(days int, now time.Time) error {
	if days <= 0 {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cutoff := now.AddDate(0, 0, -days).UnixMilli()
	return s.remove(func(r indexRow) bool { return r.Used < cutoff })
}

func (s *Store) Delete(id string, group bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !formulaid.Valid(id) {
		return errMissing
	}
	return s.remove(func(r indexRow) bool {
		if group {
			return r.Formula.FormulaID == id
		}
		return r.ID == id
	})
}

func (s *Store) Clear() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.load(); err != nil {
		return err
	}
	skipped := s.skipped
	s.skipped = 0
	if err := s.commit([]indexRow{}); err != nil {
		if len(s.rows) > 0 {
			s.skipped = skipped
		}
		return err
	}
	return nil
}

func (s *Store) Move(id, folder string) error { return s.updateFavorite(id, nil, folder) }
func (s *Store) updateFavorite(id string, name *string, folder string) error {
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
		if r.ID != id {
			continue
		}
		rows := slices.Clone(s.rows)
		rows[i].Folder = folder
		if name != nil {
			rows[i].Name = *name
		}
		return s.commit(rows)
	}
	return errMissing
}

// Resolve the active page in one pass, without returning full sources to Vue.
func (s *Store) MarkFavorites(page *Page) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.load(); err != nil {
		return err
	}
	ids := make(map[Formula]string, len(s.rows))
	for _, r := range s.rows {
		ids[s.key(r.Formula)] = r.ID
	}
	for i := range page.Items {
		item := &page.Items[i]
		item.FavoriteID = ids[s.key(item.formula)]
	}
	return nil
}

func preambleHint(source, query string) string {
	var hint string
	for line := range strings.Lines(source) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		hint = line
		if query == "" || strings.Contains(strings.ToLower(line), query) {
			break
		}
	}
	runes := []rune(hint)
	if len(runes) > 120 {
		return string(runes[:120]) + "…"
	}
	return hint
}

func (s *Store) Edit(id, name, folder string) error {
	name, folder = strings.TrimSpace(name), strings.TrimSpace(folder)
	if len([]rune(name)) > 80 || strings.ContainsAny(name, "\r\n\x00") {
		return errors.New("名称最多 80 个字符")
	}
	return s.updateFavorite(id, &name, folder)
}

// Empty destination dissolves a folder without removing its members.
func (s *Store) RenameFolder(folder, destination string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	destination = strings.TrimSpace(destination)
	if folder == "" || len([]rune(destination)) > 48 || strings.ContainsAny(destination, "\r\n\x00") {
		return errors.New("文件夹名称无效")
	}
	if err := s.load(); err != nil {
		return err
	}
	rows := slices.Clone(s.rows)
	found := false
	for i, r := range rows {
		if destination != "" && r.Folder == destination && folder != destination {
			return errors.New("文件夹名称已存在")
		}
		if r.Folder == folder {
			rows[i].Folder = destination
			found = true
		}
	}
	if !found {
		return errMissing
	}
	return s.commit(rows)
}

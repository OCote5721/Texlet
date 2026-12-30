package main

import (
	"context"
	"errors"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"texlet.local/app/internal/formulaid"
	"texlet.local/app/internal/history"
)

// The result may be an older preview restored by undo, not the latest compile.
func (j *compileJobs) page(win *application.WebviewWindow, id int) (compiledPage, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if session := j.sessions[win]; session != nil {
		if id > 0 && id == session.resultID {
			return session.latest, nil
		}
		if old, ok := session.retained[id]; ok {
			return old, nil
		}
	}
	return compiledPage{}, errPreviewChanged
}

func (s *DesktopService) notifyHistory(err error) {
	if s.app == nil {
		return
	}
	if err != nil {
		s.app.Event.Emit("history:error", "历史记录操作失败 · "+err.Error())
	} else if s.historyWindow != nil {
		s.historyWindow.DispatchWailsEvent(&application.CustomEvent{Name: "history:changed"})
	}
}

func (s *DesktopService) recordHistory(a compiledPage, transferred bool) {
	if s.history == nil {
		return
	}
	prefs := s.Settings()
	if prefs.HistoryMode == "off" || (!transferred && prefs.HistoryMode != "all") {
		return
	}
	f, snap := storedFormula(a)
	now := time.Now()
	err := s.history.Save(f, a.thumbnail, snap, now)
	if err == nil {
		err = s.history.Prune(prefs.HistoryDays, now)
	}
	s.notifyHistory(err)
}

func storedFormula(a compiledPage) (history.Formula, history.Snapshot) {
	f := history.Formula{FormulaID: a.formulaID, Body: a.Source.Body, Preamble: a.Source.Preamble, Mode: a.Source.Mode, Size: a.SizePT, Color: a.Source.Color}
	if a.Auto {
		f.Mode = "Auto"
	}
	if f.Color == "" {
		f.Color = "#000000"
	}
	snap := history.Snapshot{PDF: a.PDF}
	if c := a.outline; c != nil {
		c.mu.Lock()
		if c.opts.PreservesPage() && len(c.data) > 0 && len(c.data) <= 2<<20 {
			snap = history.Snapshot{PDF: c.data, Outlined: true}
		}
		c.mu.Unlock()
	}
	if a.BaselineBP != nil {
		snap.Baseline = *a.BaselineBP
	}
	return f, snap
}

func (s *DesktopService) expireHistory() {
	if s.history != nil {
		s.notifyHistory(s.history.Prune(s.Settings().HistoryDays, time.Now()))
	}
}

func (s *DesktopService) OpenHistory() {
	w := s.historyWindow
	w.UnMinimise()
	w.Show()
	w.Focus()
	w.DispatchWailsEvent(&application.CustomEvent{Name: "history:open"})
}

func (s *DesktopService) HistoryPage(query, group string, offset int) (history.Page, error) {
	if err := s.history.Prune(s.Settings().HistoryDays, time.Now()); err != nil {
		return history.Page{}, err
	}
	page, err := s.history.List(query, group, offset)
	if err == nil && s.library != nil {
		err = s.library.MarkFavorites(&page)
	}
	return page, err
}

func (s *DesktopService) DeleteHistory(id string, group bool) error {
	err := s.history.Delete(id, group)
	if err == nil {
		s.notifyHistory(nil)
	}
	return err
}

func (s *DesktopService) ClearHistory() error {
	err := s.history.Clear()
	if err == nil {
		s.notifyHistory(nil)
	}
	return err
}

// A restore never overwrites an unsaved editor or runs TeX. The new window
// consumes its seed once, after the frontend is ready to initialise its draft.
func (s *DesktopService) RestoreVersion(id string) error {
	e, err := s.history.Metadata(id)
	if err != nil {
		return err
	}
	return s.restoreEntry(e)
}

func (s *DesktopService) restoreEntry(e history.Entry) error {
	f := e.Formula
	draft := CompileRequest{FormulaID: f.FormulaID, Body: f.Body, Preamble: f.Preamble, Color: f.Color, Mode: f.Mode, Size: f.Size}
	application.InvokeAsync(func() { s.createDraft(&draft) })
	return nil
}

func (s *DesktopService) DuplicateFormula(ctx context.Context, draft CompileRequest) error {
	if !s.editors.contains(caller(ctx)) {
		return errors.New("请先选择编辑窗口")
	}
	draft.FormulaID = formulaid.New()
	application.InvokeAsync(func() { s.createDraft(&draft) })
	return nil
}

func (s *DesktopService) InitialDraft(ctx context.Context) *CompileRequest {
	s.jobs.mu.Lock()
	defer s.jobs.mu.Unlock()
	if session := s.jobs.sessions[caller(ctx)]; session != nil {
		seed := session.initial
		session.initial = nil
		return seed
	}
	return nil
}

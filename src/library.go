package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image/png"
	"time"

	"texlet.local/app/internal/history"
	"texlet.local/app/internal/latexit"
)

func (s *DesktopService) LibraryPage(query, folder string, offset int) (history.Page, error) {
	return s.library.Library(query, folder, offset)
}

func (s *DesktopService) UnfiledPage(query string, offset int) (history.Page, error) {
	return s.library.Unfiled(query, offset)
}

func (s *DesktopService) EditFavorite(id, name, folder string) error {
	return s.libraryChanged(s.library.Edit(id, name, folder))
}
func (s *DesktopService) RenameFolder(folder, name string) error {
	return s.libraryChanged(s.library.RenameFolder(folder, name))
}

func (s *DesktopService) libraryChanged(err error) error {
	if err == nil {
		s.notifyHistory(nil)
	}
	return err
}

func (s *DesktopService) FavoritePreview(ctx context.Context, id int) (bool, error) {
	var a compiledPage
	if id < 0 {
		o, err := s.originalForTransfer(ctx, id, "")
		if err != nil {
			return false, err
		}
		a = o.record
	} else {
		p, err := s.jobs.page(caller(ctx), id)
		if err != nil {
			return false, err
		}
		a = p
	}
	f, snap := storedFormula(a)
	return s.addFavorite(f, a.thumbnail, snap)
}
func (s *DesktopService) addFavorite(f history.Formula, preview string, snapshot history.Snapshot) (bool, error) {
	added, err := s.library.AddFavorite(f, preview, snapshot, time.Now())
	if added {
		s.notifyHistory(nil)
	}
	return added, err
}

func (s *DesktopService) FavoriteVersion(id string) error {
	e, err := s.history.Get(id)
	if err != nil {
		return err
	}
	_, err = s.addFavorite(e.Formula, e.Preview, e.Snapshot)
	return err
}
func (s *DesktopService) RemoveFavorite(id string) error {
	return s.libraryChanged(s.library.Delete(id, false))
}
func (s *DesktopService) RestoreFavorite(id string) error {
	e, err := s.library.Metadata(id)
	if err != nil {
		return err
	}
	return s.restoreEntry(e)
}

// Never recompile a stored source or start an external converter on drag.
func storedTransfer(ctx context.Context, e history.Entry, embed bool) (exportFormat, []byte, error) {
	f := e.Formula
	meta := latexit.Formula{FormulaID: f.FormulaID, Body: f.Body, Preamble: f.Preamble, Mode: f.Mode, Size: f.Size, Color: f.Color, Baseline: e.Baseline}
	if len(e.PDF) > 0 {
		data := e.PDF
		var err error
		if embed {
			data, err = latexit.Embed(ctx, data, meta, e.Outlined, product.Version)
		}
		return formats["pdf"], data, err
	}
	if e.Preview == "" {
		return formats["text"], []byte(f.Body), nil
	}
	data, err := base64.StdEncoding.DecodeString(e.Preview)
	cfg, decodeErr := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || decodeErr != nil || cfg.Width > 640 || cfg.Height > 180 {
		return exportFormat{}, nil, errors.New("无法读取预览，请恢复后手动编译")
	}
	if embed {
		data, err = latexit.EmbedBitmap(ctx, data, meta)
	}
	return formats["png"], data, err
}

func (s *DesktopService) DragStored(ctx context.Context, id string, library bool) error {
	return s.transferStored(ctx, id, library, false)
}

func (s *DesktopService) CopyStored(ctx context.Context, id string, library bool) error {
	return s.transferStored(ctx, id, library, true)
}
func (s *DesktopService) transferStored(ctx context.Context, id string, library, copying bool) error {
	win := caller(ctx)
	if win == nil || win != s.historyWindow {
		return errors.New("请从历史记录或收藏库拖出")
	}
	store := s.history
	if library {
		store = s.library
	}
	e, err := store.Get(id)
	if err != nil {
		return err
	}
	embed := s.Settings().EmbedSource
	format, data, err := storedTransfer(ctx, e, embed)
	if err != nil {
		return err
	}
	if e.MissingPDF || (len(e.PDF) == 0 && e.MissingPNG) {
		return errors.New("快照文件丢失，请恢复后手动编译")
	}
	if embed != s.Settings().EmbedSource {
		return errPreviewChanged
	}
	if copying {
		return format.copyToPasteboard(data, "")
	}
	return format.drag(win, data, func() {})
}

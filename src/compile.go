package main

import (
	"context"
	"encoding/base64"
	"errors"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"texlet.local/app/internal/formulaid"
	"texlet.local/app/internal/history"
	"texlet.local/app/internal/tex"
)

type CompileRequest struct {
	FormulaID string  `json:"formulaID,omitempty"`
	Preamble  string  `json:"preamble"`
	Body      string  `json:"body"`
	Mode      string  `json:"mode"`
	Color     string  `json:"color"`
	Size      float64 `json:"size"`
	Revision  int     `json:"revision"`
	Auto      bool    `json:"auto,omitempty"`
	Retain    []int   `json:"retain,omitempty"`
}

type CompileResult struct {
	ResultID  int     `json:"resultID"`
	Image     string  `json:"image"`
	Width     float64 `json:"width"`
	Height    float64 `json:"height"`
	Message   string  `json:"message"`
	Log       string  `json:"log"`
	Section   string  `json:"section"`
	Line      int     `json:"line"`
	Revision  int     `json:"revision"`
	Cancelled bool    `json:"cancelled"`
}

type compiledPage struct {
	outline *outlineCache
	tex.Artifact
	formulaID string
	thumbnail string
}

// Only a registered editor can submit a job. The window comes from Wails,
// never from a client-supplied window number or the currently focused window.
type compileSession struct {
	// Negative IDs are window-local originals. They never enter the compiler
	// or its transformed-output cache.
	imports      map[int]*originalPreview
	nextImport   int
	retained     map[int]compiledPage
	resultID     int
	output       preparedExport
	cancelOutput context.CancelFunc
	cancel       context.CancelFunc
	latest       compiledPage
	initial      *CompileRequest
	defaultID    string
	revision     int
}

type compileJobs struct {
	mu       sync.Mutex
	running  sync.WaitGroup
	sessions map[*application.WebviewWindow]*compileSession
	stopped  bool
}

func (j *compileJobs) open(win *application.WebviewWindow) { j.openDraft(win, nil) }
func (j *compileJobs) openDraft(win *application.WebviewWindow, initial *CompileRequest) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.stopped {
		return
	}
	if j.sessions == nil {
		j.sessions = make(map[*application.WebviewWindow]*compileSession)
	}
	j.sessions[win] = &compileSession{initial: initial, defaultID: formulaid.New()}
}

// Keep the original, unmodified PDFs for at most four import undo/redo
// checkpoints in this window. Never accept PDF data from the frontend.
func (session *compileSession) retain(ids []int) {
	keep := make(map[int]compiledPage)
	for _, id := range ids[:min(len(ids), 4)] {
		if id == session.resultID && id > 0 {
			keep[id] = session.latest
		} else if page, ok := session.retained[id]; ok {
			keep[id] = page
		}
	}
	session.retained = keep
}

func (session *compileSession) stop() {
	if session.cancel != nil {
		session.cancel()
	}
	if session.cancelOutput != nil {
		session.cancelOutput()
	}
}

func (j *compileJobs) close(win *application.WebviewWindow) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if session := j.sessions[win]; session != nil {
		session.stop()
	}
	delete(j.sessions, win)
}

func (j *compileJobs) shutdown() {
	j.mu.Lock()
	j.stopped = true
	for _, session := range j.sessions {
		session.stop()
	}
	clear(j.sessions)
	j.mu.Unlock()
	j.running.Wait()
}

func caller(ctx context.Context) *application.WebviewWindow {
	w, _ := ctx.Value(application.WindowKey).(*application.WebviewWindow)
	return w
}

func (s *DesktopService) CancelCompile(ctx context.Context) {
	j := &s.jobs
	j.mu.Lock()
	defer j.mu.Unlock()
	if session := j.sessions[caller(ctx)]; session != nil && session.cancel != nil {
		session.cancel()
	}
}

func (s *DesktopService) Compile(ctx context.Context, req CompileRequest) (result CompileResult) {
	j := &s.jobs
	win := caller(ctx)
	j.mu.Lock()
	session := j.sessions[win]
	if session == nil || session.cancel != nil {
		j.mu.Unlock()
		return CompileResult{Revision: req.Revision, Message: "当前窗口已关闭或正在编译"}
	}
	ctx, cancel := context.WithCancel(ctx)
	session.cancel = cancel
	j.running.Add(1)
	j.mu.Unlock()

	artifact := compiledPage{formulaID: req.FormulaID}
	if !formulaid.Valid(artifact.formulaID) {
		artifact.formulaID = session.defaultID
	}
	var output preparedExport
	defer func() {
		j.mu.Lock()
		if ctx.Err() != nil || j.sessions[win] != session {
			result = CompileResult{Revision: req.Revision, Cancelled: true}
		} else if result.Image != "" {
			session.retain(req.Retain)
			session.latest = artifact
			session.resultID++
			result.ResultID = session.resultID
			session.output = output
			session.revision = req.Revision
		}
		session.cancel = nil
		j.mu.Unlock()
		if result.ResultID > 0 {
			s.recordHistory(artifact, false)
		}
		cancel()
		j.running.Done()
	}()

	prefs := s.Settings()
	c := tex.Compiler{XeLaTeX: tex.XeLaTeX{Path: prefs.XeLaTeXPath}, GhostscriptPath: prefs.GhostscriptPath}
	source := tex.Source{Preamble: req.Preamble, Body: req.Body, Mode: req.Mode, Color: req.Color}
	result.Revision = req.Revision
	var err error
	artifact.Artifact, result.Log, err = c.Compile(ctx, source, req.Size)
	artifact.Auto = req.Auto
	artifact.outline = &outlineCache{}
	if err == nil {
		var image []byte
		var log string
		// Prepare the default transfer before the first mouse drag. An export
		// failure must not prevent previewing a valid typeset page.
		display := artifact.Artifact
		if key, e := prefs.exportKey(); e == nil && key.format.Value != "mathml" {
			if ready, e := key.prepare(ctx, artifact, ""); e == nil {
				output = ready
				if key.format.Extension == ".pdf" && key.opts.PreservesPage() {
					display.PDF = output.data
				}
			}
		}
		image, log, err = c.Preview(ctx, display)
		if log != "" {
			result.Log += "\n[Preview]\n" + log
		}
		if err == nil {
			artifact.thumbnail = history.Thumbnail(image)
			result.Image = "data:image/png;base64," + base64.StdEncoding.EncodeToString(image)
			result.Width, result.Height = artifact.WidthBP, artifact.HeightBP
			return result
		}
	}
	result.Message = err.Error()
	if errors.Is(err, context.DeadlineExceeded) {
		result.Message = "编译超时，请检查公式和导言区后重试"
	}
	var diag *tex.Diagnostic
	if errors.As(err, &diag) {
		result.Section, result.Line = diag.Section, diag.Line
	}
	return result
}

type ToolStatus struct {
	Path  string `json:"path"`
	Error string `json:"error"`
}

func (s *DesktopService) CheckTool(tool, path string) ToolStatus {
	var p string
	var err error
	switch tool {
	case "xelatexPath":
		p, err = tex.FindXeLaTeX(path)
	case "ghostscriptPath":
		p, err = tex.FindGhostscript(path)
	default:
		return ToolStatus{Error: "未知工具"}
	}
	if err != nil {
		return ToolStatus{Error: err.Error()}
	}
	return ToolStatus{Path: p}
}

func (s *DesktopService) ChooseTool() (string, error) {
	return s.app.Dialog.OpenFile().AttachToWindow(s.preferences).SetTitle("选择命令行程序").
		CanChooseFiles(true).CanChooseDirectories(false).ResolvesAliases(false).PromptForSingleSelection()
}

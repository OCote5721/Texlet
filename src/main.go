package main

import (
	_ "embed"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"texlet.local/app/internal/history"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed build/windows/AppIcon.ico
var appIcon []byte

func windowsColorRef(r, g, b uint8) *uint32 {
	value := uint32(r) | uint32(g)<<8 | uint32(b)<<16
	return &value
}

func windowsTheme(mode string) application.Theme {
	switch mode {
	case "dark":
		return application.Dark
	case "light":
		return application.Light
	default:
		return application.SystemDefault
	}
}

func windowsThemeSettings() application.ThemeSettings {
	darkBar, darkText, darkMuted, darkBorder := windowsColorRef(0x2a, 0x29, 0x27), windowsColorRef(0xf1, 0xf0, 0xee), windowsColorRef(0xa9, 0xa6, 0xa2), windowsColorRef(0x39, 0x38, 0x36)
	lightBar, lightText, lightMuted, lightBorder := windowsColorRef(0xee, 0xed, 0xeb), windowsColorRef(0x24, 0x23, 0x21), windowsColorRef(0x57, 0x55, 0x53), windowsColorRef(0xd4, 0xd2, 0xcf)
	return application.ThemeSettings{
		DarkModeActive:    &application.WindowTheme{TitleBarColour: darkBar, TitleTextColour: darkText, BorderColour: darkBorder},
		DarkModeInactive:  &application.WindowTheme{TitleBarColour: darkBar, TitleTextColour: darkMuted, BorderColour: darkBorder},
		LightModeActive:   &application.WindowTheme{TitleBarColour: lightBar, TitleTextColour: lightText, BorderColour: lightBorder},
		LightModeInactive: &application.WindowTheme{TitleBarColour: lightBar, TitleTextColour: lightMuted, BorderColour: lightBorder},
	}
}

//go:embed app.json
var metadata []byte

type Product struct {
	Name       string `json:"name"`
	Identifier string `json:"identifier"`
	Executable string `json:"executable"`
	Version    string `json:"version"`
	Build      int    `json:"build"`
	Revision   string `json:"revision"`
	BuiltAt    string `json:"builtAt"`
	Channel    string `json:"channel"`
	Tray       bool   `json:"tray"`
}

var product Product
var revision, builtAt string // Set by the linker for DEV builds.

type DesktopService struct {
	app                    *application.App
	history, library       *history.Store
	historyWindow          *application.WebviewWindow
	preferences, trayPopup *application.WebviewWindow
	editors                editorWindows
	jobs                   compileJobs
	profile                string
	mica                   bool
	mu                     sync.RWMutex
	prefs                  Settings
	shortcutItems          map[string]*application.MenuItem
	startupWarning         string
}

func main() {
	if err := json.Unmarshal(metadata, &product); err != nil {
		log.Fatal(err)
	}
	product.Revision, product.BuiltAt = revision, builtAt
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	if product.Identifier == "" || filepath.Base(product.Identifier) != product.Identifier || product.Identifier == ".." {
		log.Fatal("Invalid identifier")
	}
	s := &DesktopService{profile: filepath.Join(dir, product.Identifier)}
	s.history = history.New(s.profile)
	s.library = history.NewLibrary(s.profile)
	s.prefs, err = readSettings(s.profile)
	if err != nil {
		s.startupWarning = "读取设置时出现问题 · " + err.Error()
	}
	show := s.showEditor
	var icon []byte
	if runtime.GOOS != "darwin" {
		icon = appIcon
	}
	app := application.New(application.Options{
		Name: product.Name, Description: product.Name, Icon: icon,
		Services: []application.Service{application.NewService(s)},
		Assets:   application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Windows:  application.WindowsOptions{DisableQuitOnLastWindowClosed: product.Tray},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: product.Identifier, OnSecondInstanceLaunch: func(application.SecondInstanceData) { show() },
		},
	})
	s.app = app
	size := readWindowSize(s.profile)
	s.editors.size = size
	s.editors.options = application.WebviewWindowOptions{
		MinWidth: minWidth, MinHeight: minHeight,
		Windows:          application.WindowsWindow{Theme: windowsTheme(s.prefs.Theme), DisableMenu: true, CustomTheme: windowsThemeSettings()},
		BackgroundColour: initialBackgroundColour(s.prefs.Theme),
	}
	s.mica = configureBackdrop(&s.editors.options)
	s.createEditor()
	s.rememberSize(size)
	app.OnShutdown(s.jobs.shutdown)
	options := s.editors.options
	options.Name = "settings"
	options.Title, options.URL, options.Hidden = "设置", "/?settings", true
	options.Width, options.Height = 500, 410
	options.MinWidth, options.MinHeight = 420, 360
	if runtime.GOOS == "darwin" {
		options.Width, options.Height = 600, 300
		options.MinWidth, options.MinHeight = 560, 180
	}
	s.preferences = app.Window.NewWithOptions(options)
	options.Name, options.Title, options.URL = "history", "历史记录与收藏库", "/?history"
	options.Width, options.Height = 490, 590
	options.MinWidth, options.MinHeight = 370, 390
	s.historyWindow = app.Window.NewWithOptions(options)
	s.historyWindow.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		e.Cancel()
		application.InvokeAsync(func() {
			s.historyWindow.Hide()
			s.historyWindow.DispatchWailsEvent(&application.CustomEvent{Name: "history:closed"})
		})
	})
	s.trackPreferencesLevel()
	if err := s.history.Prune(s.prefs.HistoryDays, time.Now()); err != nil {
		s.startupWarning += "历史记录清理失败 · " + err.Error()
	}
	s.preferences.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		e.Cancel()
		application.InvokeAsync(func() { s.preferences.Hide() })
	})
	if runtime.GOOS == "darwin" {
		menu := app.NewMenu()
		mainMenu := menu.AddSubmenu(product.Name)
		mainMenu.Add("关于 " + product.Name).OnClick(func(*application.Context) { s.OpenSettings(true) })
		mainMenu.Add("设置…").SetAccelerator("CmdOrCtrl+,").OnClick(func(*application.Context) { s.OpenSettings(false) })
		mainMenu.Add("隐藏 " + product.Name).SetAccelerator("CmdOrCtrl+h").SetRole(application.Hide)
		mainMenu.Add("退出 " + product.Name).SetAccelerator("CmdOrCtrl+q").OnClick(func(*application.Context) { app.Quit() })
		file := menu.AddSubmenu("文件")
		file.Add("新建公式").SetAccelerator("CmdOrCtrl+n").OnClick(func(*application.Context) { s.NewEditor() })
		file.Add("显示编辑窗口").OnClick(func(*application.Context) { show() })
		file.Add("关闭窗口").SetAccelerator("CmdOrCtrl+w").OnClick(func(*application.Context) {
			if current := app.Window.Current(); current != nil {
				current.Close()
			}
		})
		edit := menu.AddSubmenu("编辑")
		edit.AddRole(application.Undo).AddRole(application.Redo)
		edit.AddRole(application.Cut).AddRole(application.Copy).AddRole(application.Paste).AddRole(application.SelectAll)
		view := menu.AddSubmenu("显示")
		s.shortcutItems = make(map[string]*application.MenuItem)
		addCommand := func(menu *application.Menu, command string) {
			spec := shortcuts[command]
			label := spec.Label
			if action, format, ok := strings.Cut(command, ":"); ok {
				label = formats[format].Label
				if action == "save" {
					label += "…"
				}
			}
			if command == "open" || command == "save" || command == "history" {
				label += "…"
			}
			item := menu.Add(label)
			if key := s.prefs.accelerator(command); key != "" {
				item.SetAccelerator(key)
			}
			item.OnClick(func(*application.Context) {
				if command == "history" {
					s.OpenHistory()
				} else if win := app.Window.Current(); win != nil && s.editors.contains(win) {
					win.DispatchWailsEvent(&application.CustomEvent{Name: "workspace:command", Data: command})
				}
			})
			if spec.Editable {
				s.shortcutItems[command] = item
			}
		}
		file.AddSeparator()
		addCommand(file, "duplicate")
		addCommand(file, "open")
		addCommand(file, "save")
		edit.AddSeparator()
		addCommand(edit, "compile")
		addCommand(edit, "copy")
		addCommand(edit, "paste-pdf")
		saveAs := file.AddSubmenu("导出为")
		copyAs := edit.AddSubmenu("复制为")
		for _, f := range formatList {
			addCommand(saveAs, "save:"+f.Value)
			addCommand(copyAs, "copy:"+f.Value)
		}
		addCommand(view, "history")
		addCommand(view, "preamble")
		view.AddSeparator()
		addCommand(view, "zoom-in")
		addCommand(view, "zoom-out")
		addCommand(view, "zoom-reset")
		// Give AppKit a Windows menu so it can list and switch between editors.
		windows := menu.AddSubmenu("窗口")
		menu.FindByLabel("窗口").SetRole(application.WindowMenu)
		windows.Add("最小化").SetRole(application.Minimise).SetAccelerator("CmdOrCtrl+m")
		windows.Add("缩放").SetRole(application.Zoom)
		windows.AddSeparator()
		windows.Add("全部移到前面").SetRole(application.BringAllToFront)
		app.Menu.SetApplicationMenu(menu)
		// Wails otherwise shows every hidden window on Dock reopen,
		// including the settings window that we deliberately keep hidden.
		app.Event.RegisterApplicationEventHook(events.Mac.ApplicationShouldHandleReopen, func(e *application.ApplicationEvent) {
			e.Cancel()
			show()
		})
	}
	if product.Tray {
		s.installTray(show)
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

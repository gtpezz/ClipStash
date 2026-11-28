package main

import (
	"changeme/backend/models"
	"changeme/backend/services"
	"embed"

	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	// Register a custom event whose associated data type is string.
	// This is not required, but the binding generator will pick up registered events
	// and provide a strongly typed JS/TS API for them.
	application.RegisterEvent[models.ClipItem]("clipboard:new_item")
	application.RegisterEvent[bool]("clipboard:pause_changed")
	application.RegisterEvent[string]("ui:item_selected")
}

// main function serves as the application's entry point. It initializes the application, creates a window,
// and starts a goroutine that emits a time-based event every second. It subsequently runs the application and
// logs any error that might occur.
func main() {

	storage := services.NewStorageService(50)

	clip := services.NewClipBoardService(storage)

	app := application.New(application.Options{
		Name:        "ClipStash",
		Description: "Smart buff for using",
		Services: []application.Service{
			application.NewService(storage),
			application.NewService(clip),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
	})

	storage.SetApp(app)
	clip.SetApp(app)

	mainWindow := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:         "ClipStash",
		Width:         400,
		Height:        550,
		AlwaysOnTop:   true,
		Frameless:     true,
		Hidden:        true,
		DisableResize: true,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(15, 17, 23),
		URL:              "/",
	})

	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(event *application.ApplicationEvent) {
		err := app.GlobalShortcut.Register("Alt+V", func() {
			if mainWindow.IsVisible() {
				mainWindow.Hide()
				return
			}
			mainWindow.Show()
			mainWindow.Focus()
		})
		if err != nil {
			log.Println("Ошибка регистрации хоткея:", err)
		}
	})

	mainWindow.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		event.Cancel()
		mainWindow.Hide()
	})

	mainWindow.RegisterHook(events.Common.WindowLostFocus, func(event *application.WindowEvent) {
		mainWindow.Hide()
	})

	tray := app.SystemTray.New()
	tray.SetTooltip("Clipstash")

	trayMenu := app.NewMenu()
	trayMenu.Add("Показать").OnClick(func(ctx *application.Context) {
		mainWindow.Show()
		mainWindow.Focus()
	})

	pauseItem := trayMenu.Add("Пауза слежения")
	pauseItem.OnClick(func(ctx *application.Context) {
		paused := clip.TogglePause()
		if paused {
			pauseItem.SetLabel("Возобновить слежение")
		} else {
			pauseItem.SetLabel("Пауза слежения")
		}
	})

	trayMenu.AddSeparator()
	trayMenu.Add("Выход").OnClick(func(ctx *application.Context) {
		app.Quit()
	})

	tray.SetMenu(trayMenu)

	app.Event.On("clipboard:pause_changed", func(event *application.CustomEvent) {
		if paused, ok := event.Data.(bool); ok {
			if paused {
				pauseItem.SetLabel("Возобновить слежение")
			} else {
				pauseItem.SetLabel("Пауза слежения")
			}
		}
	})

	app.Event.On("ui:item_selected", func(event *application.CustomEvent) {
		if text, ok := event.Data.(string); ok {
			_ = clip.CopyToClipboard(text)
			mainWindow.Hide()
		}
	})

	// Run the application. This blocks until the application has been exited.
	err := app.Run()

	// If an error occurred while running the application, log it and exit.
	if err != nil {
		log.Fatal(err)
	}
}

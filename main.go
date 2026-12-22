package main

import (
	"embed"
	"log"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"

	"journey/internal/attachments"
	"journey/internal/audio"
	"journey/internal/db"
	"journey/internal/platform"
	"journey/internal/service"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	platform.ConfigureInputMethod()

	dataDir, err := db.DefaultDataDir()
	if err != nil {
		log.Fatalf("init data dir: %v", err)
	}

	store, err := db.Open(filepath.Join(dataDir, "journal.db"))
	if err != nil {
		log.Fatalf("open database: %v", err)
	}

	attachmentsSvc, err := attachments.NewService(filepath.Join(dataDir, "attachments"))
	if err != nil {
		_ = store.Close()
		log.Fatalf("init attachments: %v", err)
	}

	audioPlayer := audio.NewPlayer()
	journalSvc := service.NewJournalService(store, attachmentsSvc, audioPlayer, dataDir)

	app := application.New(application.Options{
		Name:        "journey",
		Description: "Warm local desktop journaling app",
		Services: []application.Service{
			application.NewService(journalSvc),
			application.NewServiceWithOptions(attachmentsSvc, application.ServiceOptions{
				Name:  "attachments",
				Route: "/attachments",
			}),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	journalSvc.SetApp(app)

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:                      "Journey",
		Width:                      1200,
		Height:                     800,
		MinWidth:                   760,
		MinHeight:                  540,
		BackgroundColour:           application.NewRGB(251, 248, 243),
		URL:                        "/",
		DefaultContextMenuDisabled: true,
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

package ui

import (
	"embed"
	"printer/core"

	"github.com/egoist/mygo"
)

//go:embed assets
var assets embed.FS

func ShowTrayIcon(runPrintService func()) error {
	mygo.App.SetName("Web Label Printer")
	mygo.App.WhenReady(func() {
		logo, err := assets.ReadFile("assets/logo.png")
		if err != nil {
			_ = core.HandleError(err)
			mygo.Dialog.Error("Failed to load tray icon", err.Error())
			return
		}

		go func() {
			runPrintService()
		}()

		_, err = mygo.NewTray(mygo.TrayOptions{
			ID:      "main",
			Icon:    logo,
			ToolTip: "Web Label Printer",
			Menu: mygo.NewMenu([]*mygo.MenuItem{
				{
					Label: "Exit",
					Click: func(*mygo.MenuItem, *mygo.Window) {
						mygo.App.Exit(0)
					},
				},
			}),
		})

		if err != nil {
			_ = core.HandleError(err)
			mygo.Dialog.Error("Failed to create tray icon", err.Error())
			return
		}
	})

	return mygo.App.Run()
}

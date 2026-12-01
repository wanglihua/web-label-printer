package main

import (
	"fmt"

	"printer/core"
	"printer/service/auto_start_service"
	"printer/service/cert_service"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// go build -tags nomsgpack -trimpath -ldflags "-s -w -H windowsgui"

func main() {
	showMainWindow()
}

func showMainWindow() error {
	app := &mainWindow{status: "Ready"}

	mygo.App.SetName("Web Label Printer Setup")
	mygo.App.WhenReady(func() {
		app.win = mygo.NewWindow(mygo.WindowOptions{
			Title:   "Web Label Printer SetUp",
			Width:   360,
			Height:  360,
			Content: ui.View(app.view),
		})
	})

	return mygo.App.Run()
}

// mainWindow is the state of the service control window.
type mainWindow struct {
	win    *mygo.Window
	busy   bool
	status string
}

func (app *mainWindow) view(c *ui.Context) {
	ui.Column(c).Fill().Center().Gap(10).Padding(24).Children(func() {
		ui.Text(c, "Setup").FontSize(18).Bold()

		actions := []struct {
			label string
			run   func() error
		}{
			{"SSL Cert Add", func() error {
				var err = cert_service.AddStore()
				if err != nil {
					return core.HandleError(err)
				}

				return nil
			}},

			{"SSL Cert Delete", func() error {
				var err = cert_service.DelStore()
				if err != nil {
					return core.HandleError(err)
				}

				return nil
			}},
			{"Auto Start Enable", auto_start_service.Enable},
			{"Auto Start Disable", auto_start_service.Disable},
		}

		for _, action := range actions {
			if ui.Button(c, action.label).Width(220).Disabled(app.busy).Clicked() {
				app.runAction(action.label, action.run)
			}
		}

		ui.Text(c, app.status).FontSize(12).TextColor(c.Theme().TextMuted)
	})
}

func (app *mainWindow) runAction(label string, action func() error) {
	win := app.win
	app.busy = true
	app.status = fmt.Sprintf("%s...", label)

	go func() {
		err := action()
		if err != nil {
			_ = core.HandleError(err)
		}

		win.Update(func() {
			app.busy = false
			if err != nil {
				app.status = fmt.Sprintf("%s failed: %v", label, err)
				return
			}

			app.status = fmt.Sprintf("%s succeeded", label)
		})
	}()
}

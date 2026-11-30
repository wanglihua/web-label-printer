package ui

import (
	"fmt"

	"printer/core"
	"printer/service/cert_service"
	"printer/service/windows_service"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// ShowMainWindow opens the service control window and blocks until it closes.
func ShowMainWindow() error {
	app := &mainWindow{status: "Ready"}

	mygo.App.SetName("Web Label Printer")
	mygo.App.WhenReady(func() {
		app.win = mygo.NewWindow(mygo.WindowOptions{
			Title:   "Web Label Printer",
			Width:   360,
			Height:  320,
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
		ui.Text(c, "Web Label Printer").FontSize(18).Bold()

		actions := []struct {
			label string
			run   func() error
		}{
			{"Install Service", func() error {
				var err = cert_service.AddStore()
				if err != nil {
					return core.HandleError(err)
				}

				err = windows_service.Install()
				if err != nil {
					return core.HandleError(err)
				}

				return nil
			}},
			{"Remove Service", windows_service.Remove},
			{"Start Service", windows_service.Start},
			{"Stop Service", windows_service.Stop},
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

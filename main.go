package main

import (
	"github.com/PhysickStreamElements/ManualEventGenerator/ui"
	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
)

const app_name = "Mock event generator"

func main() {
	var state = ui.NewAppState()
	state.RegisterAvaliableView(ui.NewMainView())
	state.RegisterAvaliableView(ui.NewRMQManagementPanel())
	state.RegisterAvaliableView(ui.NewEventPanel())

	var win = gui.SimpleWindow(app_name, 800, 600, &state, func(w *gui.Window) {
		w.SetView(ui.MainView)
	})

	backend.Run(win)
}

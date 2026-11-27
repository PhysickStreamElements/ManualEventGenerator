package ui

import "github.com/go-gui-org/go-gui/gui"

type AppState struct {
}

func MainView(w *gui.Window) gui.View {
	var state = gui.State[AppState](w)
	_ = state

	return gui.Column(gui.ContainerCfg {
		Sizing: gui.FillFill,
		HAlign: gui.HAlignCenter,
		VAlign: gui.VAlignTop,

		Content: []gui.View {
			gui.Label("Event generator", gui.DefaultTextStyle),
		},
	})
}

package ui

import (
	"log/slog"
	"github.com/go-gui-org/go-gui/gui"
)

func MainView(w *gui.Window) gui.View {
	var state = gui.State[AppState](w)

	return gui.Row(gui.ContainerCfg {
		Sizing: gui.FillFill,
		// VAlign: gui.VAlignMiddle,
		Padding: gui.NoPadding,
		Content: []gui.View {
			w.Sidebar(gui.SidebarCfg{
				ID: "sidebar-menu",
				Open: state.IsSidebarToggled,
				Width: 200,
				Spring: gui.SpringBouncy,
				Content: sidebar(w),
			}),

			gui.Column(gui.ContainerCfg{
				Sizing: gui.FillFill,
				HAlign: gui.HAlignCenter,
				VAlign: gui.VAlignTop,

				Content: []gui.View{
					state.getCurrentView()(w),
				},
			}),
		},
	})
}

func sidebar(w *gui.Window) []gui.View {
	var state = gui.State[AppState](w)

	var outp = make([]gui.View, 0, len(state.AvaliableViews))

	for i, v := range state.AvaliableViews {
		var newEl = gui.Button(gui.ButtonCfg{
			Label: v.Name,
			Sizing: gui.FillFit,
			OnClick: func(ec gui.EventCtx) {
				slog.Info("Changing the view", slog.String("New Page Name", v.Name))
				state.currentViewIdx = i
			},
		})

		outp = append(outp, newEl)
	}

	return outp
}

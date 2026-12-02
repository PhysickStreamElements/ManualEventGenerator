package ui

import (
	"log/slog"
	"github.com/go-gui-org/go-gui/gui"
)

type PanelView struct {
	Name string
	View gui.View
}

type AppState struct {
	IsSidebarToggled bool
	currentViewIdx int

	AvaliableViews []*PanelView
}

// Initializes an appstate
func NewAppState() AppState {
	return AppState {
		IsSidebarToggled: true,
		AvaliableViews: []*PanelView{},
		currentViewIdx: 0,
	}
}

func (self *AppState) getCurrentView() gui.View {
	if self.currentViewIdx >= len(self.AvaliableViews) {
		return nil
	}
	return self.AvaliableViews[self.currentViewIdx].View
}

func (self *AppState) RegisterAvaliableView(view *PanelView) {
	if self == nil {
		slog.Warn("Failed to register an avaliable view: the app state is nil")
		return
	}

	if view == nil {
		slog.Warn("Failed to register an avaliable view: the new panel view is nil")
		return
	}

	self.AvaliableViews = append(self.AvaliableViews, view)
}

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
					state.getCurrentView(),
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

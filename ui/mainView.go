package ui

import "github.com/go-gui-org/go-gui/gui"

func NewMainView() *PanelView {
	return &PanelView {
		Name: "Index",
		View: mainMenuView(),
	}
}

func mainMenuView() gui.View {
	return gui.Column(gui.ContainerCfg {
		Sizing: gui.FillFill,
		VAlign: gui.VAlignTop,
		HAlign: gui.HAlignCenter,
		ScrollMode: gui.ScrollVerticalOnly,

		Content: []gui.View{
			gui.Text(gui.TextCfg {
				Text: "Mock event generator",
			}),
		},
	})
}

package ui

import (
	"log/slog"

	"github.com/PhysickStreamElements/ManualEventGenerator/events"
	"github.com/PhysickStreamElements/ManualEventGenerator/rmq"
	"github.com/go-gui-org/go-gui/gui"
)

type PanelView struct {
	Name string
	GenFunction func(*gui.Window) gui.View
}

type AppState struct {
	IsSidebarToggled bool
	currentViewIdx int

	AvaliableViews []*PanelView

	rmq_params *rmq.RMQ_ConnectionParams
	rmq_conn *rmq.RMQ_Connection
	edited_event *events.Event
}

// Initializes an appstate
func NewAppState() AppState {
	var state = AppState {
		IsSidebarToggled: true,
		AvaliableViews: []*PanelView{},
		currentViewIdx: 0,
		rmq_params: rmq.GetRMQParams(),
		rmq_conn: rmq.NewRMQConnection(),
		edited_event: &events.Event{},
	}

	state.rmq_conn.AbortFunc = RMQ_Abort

	return state
}

func (self *AppState) getCurrentView() func(*gui.Window) gui.View {
	if self.currentViewIdx >= len(self.AvaliableViews) {
		return nil
	}
	return self.AvaliableViews[self.currentViewIdx].GenFunction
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

package ui

import (
	"log/slog"
	"strconv"

	"github.com/PhysickStreamElements/ManualEventGenerator/rmq"
	"github.com/go-gui-org/go-gui/gui"
)

const MOCK_PROVIDER_NAME string = "manual"

func NewEventPanel() *PanelView {
	return &PanelView {
		Name: "EventPanel",
		GenFunction: event_panel_view,
	}
}

func event_panel_view(w *gui.Window) gui.View {
	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FillFill,
		VAlign:     gui.VAlignTop,
		HAlign:     gui.HAlignCenter,
		Scrollable: true,
		ScrollMode: gui.ScrollVerticalOnly,
		Padding: gui.NewPadding(10, 10, 10, 10),

		Content: []gui.View {
			gui.Text(gui.TextCfg {
				TextStyle: gui.DefaultDataGridStyle.TextStyleHeader,
				Text: "Event generation",
			}),
			event_edit_area(w),
			send_button(w),
		},
	})
}

func event_edit_area(w *gui.Window) gui.View {
	var state = gui.State[AppState](w)

	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill,
		VAlign: gui.VAlignTop,
		HAlign: gui.HAlignCenter,

		Content: []gui.View {
			gui.Text(gui.TextCfg {
				TextStyle: gui.DefaultDataGridStyle.TextStyleHeader,
				Text:      "Event",
			}),

			gui.Row(gui.ContainerCfg{
				Content: []gui.View {
					gui.Input(gui.InputCfg {
						Label:       "UserID",
						Placeholder: "*uuid*",
						Text:        state.edited_event.UserID,
						OnTextChanged: func(s string, ec gui.EventCtx) {
							gui.State[AppState](ec.Window).edited_event.UserID = s
						},
					}),

					gui.NumericInput(gui.NumericInputCfg {
						Label:       "Priority",
						Placeholder: "0",
						Text: strconv.Itoa(int(state.edited_event.Priority)),
						OnTextChanged: func(s string, ec gui.EventCtx) {
							if len(s) == 0 {
								// gui.State[AppState](ec.Window).edited_event.Priority = 0
								return
							}

							parsed, err := strconv.Atoi(s)
							if err != nil {
								slog.Warn("Failed to parse the event priority input")
								return 
							}

							gui.State[AppState](ec.Window).edited_event.Priority = parsed
						},
					}),
				},
			}),

			gui.Input(gui.InputCfg {
				Sizing: gui.FillFit,
				MaxHeight: 200,
				MaxLength: 255,
				Scrollable: true,
				Mode: gui.InputMultiline,
				Label:       "Message",
				Placeholder: "[doc:v3] 2 months of DEDO NO CU E GRITARIA eeeeeeeeeeeeeeeaEEEEEEEEEEEEEEEEaaaaaaaaaaAAAAAAAAAAAAAAAAAoooooooooooooOOOOOOOOOOOOOOOOuuuuuuuuuuuuUUUUUUUUU",
				Text:        state.edited_event.Body,
				OnTextChanged: func(s string, ec gui.EventCtx) {
					gui.State[AppState](ec.Window).edited_event.Body = s
				},
			}),
		},
	})
}

func send_button(w *gui.Window) gui.View {
	var state = gui.State[AppState](w)

	return gui.Column(gui.ContainerCfg {
		Sizing: gui.FillFit,
		VAlign: gui.VAlignTop,
		HAlign: gui.HAlignCenter,

		Content: []gui.View {
			gui.Button(gui.ButtonCfg {
				Disabled: state.rmq_conn.State != rmq.CONNECTED,
				Label: "Send",
				OnClick: func(ec gui.EventCtx) {
					var e_state = gui.State[AppState](ec.Window)
					var to_send = e_state.edited_event.String()

					if len(to_send) == 0 {
						slog.Warn("Failed to send the event", 
							slog.String("error", "failed to mashall"))
						return
					}
					slog.Info("Sending an event",
						slog.String("message", to_send))

					if err := e_state.rmq_conn.Send(to_send); err != nil {
						slog.Warn("Failed to send the event", 
							slog.String("error", err.Error()))
					}
				},
			}),
		},
	})
}

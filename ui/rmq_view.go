package ui

import (
	"log/slog"
	"strconv"

	"github.com/PhysickStreamElements/ManualEventGenerator/rmq"
	"github.com/go-gui-org/go-gui/gui"
)

func RMQ_Abort(err error) {
	slog.Error("The connection to the RMQ has been aborted",
		slog.String("error", err.Error()))
}

func NewRMQManagementPanel() *PanelView {
	return &PanelView {
		Name: "RabbitMQ",
		GenFunction: rmq_config_view,
	}
}

func rmq_config_view(w *gui.Window) gui.View {
	return gui.Column(gui.ContainerCfg {
		Sizing:     gui.FillFill,
		VAlign:     gui.VAlignTop,
		HAlign:     gui.HAlignCenter,
		Scrollable: true,
		ScrollMode: gui.ScrollVerticalOnly,
		Padding: gui.NewPadding(10, 10, 10, 10),

		Content: []gui.View{
			gui.Text(gui.TextCfg {
				TextStyle: gui.DefaultDataGridStyle.TextStyleHeader,
				Text: "RabbitMQ connection",
			}),
			rmq_params_edit(w), 
			rmq_connect_btn(w),
		},
	})
}

func rmq_connect_btn(w *gui.Window) gui.View {
	var state = gui.State[AppState](w)

	var title = func() string {
		switch state.rmq_conn.State {
		case rmq.CONNECTED:
			return "Disconnect"
		case rmq.CONNECTING:
			return "Connecting..."
		case rmq.DISCONNECTED:
			return "Connect"
		}
		return "Connect"
	}

	return gui.Column(gui.ContainerCfg {
		Sizing: gui.FillFit,
		VAlign: gui.VAlignTop,
		HAlign: gui.HAlignCenter,

		Content: []gui.View {
			gui.Button(gui.ButtonCfg {
				Label: title(),

				OnClick: func(ec gui.EventCtx) {
					if state.rmq_conn.State == rmq.DISCONNECTED {
						var err = state.rmq_conn.Connect(&state.rmq_params)
						if err != nil {
							slog.Warn("Failed to connect to rabbitMQ", slog.String("error", err.Error()))
						}
					} else {
						state.rmq_conn.Disconnect()
					}
				},
			}),
		},
	})
}

func rmq_params_edit(w *gui.Window) gui.View {
	var state = gui.State[AppState](w)

	return gui.Column(gui.ContainerCfg {
		Sizing: gui.FillFill,
		VAlign: gui.VAlignTop,
		HAlign: gui.HAlignCenter,

		Content: []gui.View {
			gui.Text(gui.TextCfg {
				TextStyle: gui.DefaultDataGridStyle.TextStyleHeader,
				Text:      "Connection params",
			}),

			gui.Row(gui.ContainerCfg {
				Content: []gui.View {
					gui.Input(gui.InputCfg {
						Label:       "Address",
						Placeholder: "dev",
						Text:        state.rmq_params.Address,
						OnTextChanged: func(s string, ec gui.EventCtx) {
							gui.State[AppState](ec.Window).rmq_params.Address = s
						},
					}),

					gui.NumericInput(gui.NumericInputCfg {
						Label:       "Port",
						Placeholder: "dev",
						Text: strconv.Itoa(int(state.rmq_params.Port)),
						OnTextChanged: func(s string, ec gui.EventCtx) {
							if len(s) == 0 {
								gui.State[AppState](ec.Window).rmq_params.Port = 0
								return
							}

							parsed, err := strconv.Atoi(s)
							if err != nil {
								slog.Warn("Failed to parse the port input")
								return 
							} 

							gui.State[AppState](ec.Window).rmq_params.Port = uint16(parsed)
						},
					}),

					gui.Input(gui.InputCfg {
						Label:       "Queue name",
						Placeholder: "events",
						Text:        state.rmq_params.QueueName,
						OnTextChanged: func(s string, ec gui.EventCtx) {
							gui.State[AppState](ec.Window).rmq_params.QueueName = s
						},
					}),

				},
			}),

			gui.Row(gui.ContainerCfg {
				Content: []gui.View {
					gui.Input(gui.InputCfg {
						Label:       "Username",
						Placeholder: "dev",
						Text:        state.rmq_params.Username,
						OnTextChanged: func(s string, ec gui.EventCtx) {
							gui.State[AppState](ec.Window).rmq_params.Username = s
						},
					}),

					gui.Input(gui.InputCfg {
						Label:       "Password",
						Placeholder: "dev",
						Text:        state.rmq_params.Password,
						OnTextChanged: func(s string, ec gui.EventCtx) {
							gui.State[AppState](ec.Window).rmq_params.Password = s
							// fmt.Printf("New text: '%s'\n", s)
						},
					}),
				},
			}),

		},
	})
}

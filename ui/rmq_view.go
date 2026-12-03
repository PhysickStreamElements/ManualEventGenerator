package ui

import (
	"log/slog"
	"strconv"

	"github.com/go-gui-org/go-gui/gui"
)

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
		ScrollMode: gui.ScrollVerticalOnly,

		Content: []gui.View{
			gui.Text(gui.TextCfg {
				TextStyle: gui.DefaultDataGridStyle.TextStyleHeader,
				Text: "RabbitMQ connection",
			}),
			rmq_params_edit(w), 
		},
	})
}

func rmq_params_edit(w *gui.Window) gui.View {
	var state = gui.State[AppState](w)

	return gui.Column(gui.ContainerCfg {
		Sizing: gui.FillFill,
		VAlign: gui.VAlignTop,
		HAlign: gui.HAlignCenter,
		Padding: gui.NewPadding(10, 10, 10, 10),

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

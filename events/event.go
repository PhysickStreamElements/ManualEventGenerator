package events

import (
	"encoding/json"
	"log/slog"
)

// The event that causes the message to appear.
// For example, the twitch bits message
type Event struct {
	// Provider-dependent user ID
	UserID string
	// Name of the provider. Each adapter should have their unique names
	// For exmaple, 'twitch' or 'youtube'
	Provider string

	// The message that user sent
	Body string

	Priority int
}

func (self *Event) String() string {
	var parsed, err = json.Marshal(self)
	if err != nil { 
		slog.Error("Failed to serialize the event struct",
			slog.String("error", err.Error()))
		return ""
	}
	return string(parsed)
}

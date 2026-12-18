package niri

import (
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/soderluk/nirimgr/internal/connection"
	"github.com/soderluk/nirimgr/internal/domain/event"
	"github.com/soderluk/nirimgr/internal/domain/model"
)

// EventStream listens on the events in Niri event-stream.
//
// The function will use a goroutine to return the event model.
// Inspiration from: https://github.com/probeldev/niri-float-sticky
func (c *SocketClient) EventStream() (<-chan event.Event, error) {
	stream := make(chan event.Event)
	socket := connection.Socket()

	go func() {
		defer connection.PutSocket(socket)
		defer socket.Close()
		defer close(stream)

		for line := range socket.Recv() {
			if len(line) < 2 {
				continue
			}

			var raw map[string]json.RawMessage

			if err := json.Unmarshal(line, &raw); err != nil {
				slog.Error("Error decoding JSON", "error", err.Error())
				continue
			}
			_, ev, err := event.ParseEvent(raw)
			if err != nil {
				slog.Error("Could not parse event!", "event", raw, "error", err.Error())
			}
			stream <- ev
		}
	}()

	if err := socket.Send(fmt.Sprintf("\"%s\"", model.EventStream)); err != nil {
		return nil, fmt.Errorf("error requesting event stream: %w", err)
	}

	return stream, nil
}

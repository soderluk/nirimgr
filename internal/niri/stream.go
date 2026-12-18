package niri

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"

	"github.com/soderluk/nirimgr/internal/domain/event"
	"github.com/soderluk/nirimgr/internal/domain/model"
)

// EventStream listens on the events in Niri event-stream.
//
// Connection errors and an error reply from niri are returned directly. After that,
// events are sent on the channel until the stream ends, when the channel is closed.
// Lines that cannot be parsed into an event are logged and skipped.
// Inspiration from: https://github.com/probeldev/niri-float-sticky
func (c *SocketClient) EventStream() (<-chan event.Event, error) {
	conn, reader, _, err := c.open(model.EventStream)
	if err != nil {
		return nil, err
	}

	stream := make(chan event.Event)
	go func() {
		defer func() { _ = conn.Close() }()
		defer close(stream)

		for {
			line, err := readLine(reader)
			if err != nil {
				if !errors.Is(err, io.EOF) {
					slog.Error("Could not read from event stream", "error", err.Error())
				}
				return
			}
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
				continue
			}
			stream <- ev
		}
	}()

	return stream, nil
}

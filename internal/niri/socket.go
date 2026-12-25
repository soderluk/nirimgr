package niri

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"sort"

	"github.com/soderluk/nirimgr/internal/domain/action"
	"github.com/soderluk/nirimgr/internal/domain/model"
)

// SocketClient implements Client on top of the niri unix socket.
//
// niri handles one request per connection, so every call dials a new connection.
type SocketClient struct {
	path string
	dial func(path string) (net.Conn, error)
}

// NewSocketClient returns a SocketClient for the socket in NIRI_SOCKET.
func NewSocketClient() *SocketClient {
	return &SocketClient{
		path: os.Getenv("NIRI_SOCKET"),
		dial: func(path string) (net.Conn, error) { return net.Dial("unix", path) },
	}
}

// reply is a single reply from the niri socket.
type reply struct {
	Ok  json.RawMessage `json:"Ok"`
	Err *string         `json:"Err"`
}

// connect opens a new connection to the niri socket.
func (c *SocketClient) connect() (net.Conn, error) {
	if c.path == "" {
		return nil, errors.New("NIRI_SOCKET is not set")
	}
	conn, err := c.dial(c.path)
	if err != nil {
		return nil, fmt.Errorf("could not connect to niri socket: %w", err)
	}
	return conn, nil
}

// open connects to the socket, sends the request and reads the first reply.
//
// The caller must close the returned connection; the reader can be used to read further lines.
func (c *SocketClient) open(request any) (net.Conn, *bufio.Reader, json.RawMessage, error) {
	conn, err := c.connect()
	if err != nil {
		return nil, nil, nil, err
	}
	data, err := json.Marshal(request)
	if err != nil {
		_ = conn.Close()
		return nil, nil, nil, fmt.Errorf("could not encode request: %w", err)
	}
	slog.Debug("niri request", "request", string(data))
	if _, err := conn.Write(append(data, '\n')); err != nil {
		_ = conn.Close()
		return nil, nil, nil, fmt.Errorf("could not send request: %w", err)
	}

	reader := bufio.NewReader(conn)
	line, err := readLine(reader)
	if err != nil {
		_ = conn.Close()
		return nil, nil, nil, fmt.Errorf("could not read reply: %w", err)
	}
	var r reply
	if err := json.Unmarshal(line, &r); err != nil {
		_ = conn.Close()
		return nil, nil, nil, fmt.Errorf("could not decode reply: %w", err)
	}
	if r.Err != nil {
		_ = conn.Close()
		return nil, nil, nil, fmt.Errorf("niri returned an error: %s", *r.Err)
	}
	return conn, reader, r.Ok, nil
}

// request sends a single request and returns the Ok payload of the reply.
func (c *SocketClient) request(request any) (json.RawMessage, error) {
	conn, _, ok, err := c.open(request)
	if err != nil {
		return nil, err
	}
	_ = conn.Close()
	return ok, nil
}

// readLine reads one line, without the trailing newline.
//
// Unlike bufio.Scanner it has no line length limit, which matters for large replies.
func readLine(r *bufio.Reader) ([]byte, error) {
	line, err := r.ReadBytes('\n')
	if err != nil && (!errors.Is(err, io.EOF) || len(line) == 0) {
		return nil, err
	}
	if n := len(line); n > 0 && line[n-1] == '\n' {
		line = line[:n-1]
	}
	return line, nil
}

// PerformAction performs the given action.
//
// The action is one of the actions that niri can handle.
// The supported actions are defined here: https://docs.rs/niri-ipc/latest/niri_ipc/enum.Action.html
func (c *SocketClient) PerformAction(a action.Action) error {
	name := a.GetName()
	actionData, err := structToMap(a)
	if err != nil {
		return fmt.Errorf("could not convert action %s: %w", name, err)
	}
	if _, err := c.request(map[string]any{
		"Action": map[string]any{name: actionData},
	}); err != nil {
		return fmt.Errorf("could not perform action %s: %w", name, err)
	}
	return nil
}

// Send sends a simple request to the niri socket and returns the payload for it.
//
// niri replies with {"Ok":{"<Request>":<payload>}}; the <payload> is returned.
// The request is one of the requests that niri can handle.
// The supported requests are defined here: https://docs.rs/niri-ipc/latest/niri_ipc/enum.Request.html
func (c *SocketClient) Send(req model.NiriRequest) ([]byte, error) {
	ok, err := c.request(req)
	if err != nil {
		return nil, fmt.Errorf("could not send request %s: %w", req, err)
	}
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(ok, &payload); err != nil {
		return nil, fmt.Errorf("could not decode reply to %s: %w", req, err)
	}
	data, found := payload[string(req)]
	if !found {
		return nil, fmt.Errorf("reply to %s has no %s payload", req, req)
	}
	return data, nil
}

// ListWindows returns the current list of windows from Niri IPC.
func (c *SocketClient) ListWindows() ([]*model.Window, error) {
	var windows []*model.Window
	if err := c.sendAndDecode(model.Windows, &windows); err != nil {
		return nil, err
	}
	return windows, nil
}

// ListWorkspaces returns the current list of workspaces from Niri IPC.
func (c *SocketClient) ListWorkspaces() ([]*model.Workspace, error) {
	var workspaces []*model.Workspace
	if err := c.sendAndDecode(model.Workspaces, &workspaces); err != nil {
		return nil, err
	}
	return workspaces, nil
}

// ListOutputs returns the current list of outputs from Niri IPC, sorted by name.
func (c *SocketClient) ListOutputs() ([]*model.Output, error) {
	var outputMap map[string]*model.Output
	if err := c.sendAndDecode(model.Outputs, &outputMap); err != nil {
		return nil, err
	}
	outputs := make([]*model.Output, 0, len(outputMap))
	for _, output := range outputMap {
		outputs = append(outputs, output)
	}
	sort.Slice(outputs, func(i, j int) bool { return outputs[i].Name < outputs[j].Name })
	return outputs, nil
}

// sendAndDecode sends the request and decodes its payload into v.
func (c *SocketClient) sendAndDecode(req model.NiriRequest, v any) error {
	data, err := c.Send(req)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("could not decode %s: %w", req, err)
	}
	return nil
}

// structToMap converts a go struct to a map.
func structToMap(a any) (map[string]any, error) {
	var m map[string]any
	b, err := json.Marshal(a)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(b, &m)
	// Remove both "Name" and "name" from the map if present.
	delete(m, "Name")
	delete(m, "name")
	return m, err
}

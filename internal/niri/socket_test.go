// socket_test.go: Unit tests for socket.go and stream.go
package niri

import (
	"bufio"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/soderluk/nirimgr/internal/domain/action"
	"github.com/soderluk/nirimgr/internal/domain/event"
	"github.com/soderluk/nirimgr/internal/domain/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeNiri returns a SocketClient connected to an in-memory niri server.
//
// For each connection the server reads one request line, stores it in requests
// and writes the given reply lines before closing the connection.
func fakeNiri(t *testing.T, replies ...string) (*SocketClient, <-chan string) {
	t.Helper()
	requests := make(chan string, 10)
	client := &SocketClient{
		path: "fake",
		dial: func(string) (net.Conn, error) {
			server, conn := net.Pipe()
			go func() {
				defer func() { _ = server.Close() }()
				line, err := bufio.NewReader(server).ReadString('\n')
				if err != nil {
					return
				}
				requests <- line
				for _, r := range replies {
					if _, err := server.Write([]byte(r + "\n")); err != nil {
						return
					}
				}
			}()
			return conn, nil
		},
	}
	return client, requests
}

func TestNewSocketClientUsesNiriSocket(t *testing.T) {
	t.Setenv("NIRI_SOCKET", "/tmp/niri.sock")
	assert.Equal(t, "/tmp/niri.sock", NewSocketClient().path)
}

func TestConnectWithoutSocketPath(t *testing.T) {
	c := &SocketClient{}
	err := c.PerformAction(action.Quit{AName: action.AName{Name: "Quit"}})
	assert.ErrorContains(t, err, "NIRI_SOCKET is not set")
}

func TestConnectDialError(t *testing.T) {
	c := &SocketClient{
		path: "fake",
		dial: func(string) (net.Conn, error) { return nil, errors.New("boom") },
	}
	_, err := c.ListWindows()
	assert.ErrorContains(t, err, "boom")
}

func TestPerformAction(t *testing.T) {
	c, requests := fakeNiri(t, `{"Ok":"Handled"}`)
	err := c.PerformAction(action.FocusWindow{AName: action.AName{Name: "FocusWindow"}, ID: 5})
	require.NoError(t, err)
	assert.JSONEq(t, `{"Action":{"FocusWindow":{"id":5}}}`, <-requests)
}

func TestPerformActionErrorReply(t *testing.T) {
	c, _ := fakeNiri(t, `{"Err":"no such window"}`)
	err := c.PerformAction(action.FocusWindow{AName: action.AName{Name: "FocusWindow"}, ID: 5})
	assert.ErrorContains(t, err, "no such window")
}

func TestPerformActionNoReply(t *testing.T) {
	c, _ := fakeNiri(t)
	err := c.PerformAction(action.FocusWindow{AName: action.AName{Name: "FocusWindow"}, ID: 5})
	assert.Error(t, err)
}

func TestSend(t *testing.T) {
	c, requests := fakeNiri(t, `{"Ok":{"Version":"25.08"}}`)
	data, err := c.Send(model.Version)
	require.NoError(t, err)
	assert.JSONEq(t, `"25.08"`, string(data))
	assert.Equal(t, "\"Version\"\n", <-requests)
}

func TestSendMissingPayload(t *testing.T) {
	c, _ := fakeNiri(t, `{"Ok":{"Other":1}}`)
	_, err := c.Send(model.Version)
	assert.ErrorContains(t, err, "no Version payload")
}

func TestSendInvalidReply(t *testing.T) {
	c, _ := fakeNiri(t, `not json`)
	_, err := c.Send(model.Version)
	assert.Error(t, err)
}

func TestListWindows(t *testing.T) {
	c, _ := fakeNiri(t, `{"Ok":{"Windows":[{"id":1,"title":"a"},{"id":2,"title":"b"}]}}`)
	windows, err := c.ListWindows()
	require.NoError(t, err)
	require.Len(t, windows, 2)
	assert.Equal(t, uint64(2), windows[1].ID)
	assert.Equal(t, "b", windows[1].Title)
}

func TestListWorkspaces(t *testing.T) {
	c, _ := fakeNiri(t, `{"Ok":{"Workspaces":[{"id":3,"name":"scratchpad","is_focused":true}]}}`)
	workspaces, err := c.ListWorkspaces()
	require.NoError(t, err)
	require.Len(t, workspaces, 1)
	assert.Equal(t, "scratchpad", workspaces[0].Name)
	assert.True(t, workspaces[0].IsFocused)
}

func TestListOutputsSortedByName(t *testing.T) {
	c, _ := fakeNiri(t, `{"Ok":{"Outputs":{"HDMI-A-1":{"name":"HDMI-A-1"},"DP-1":{"name":"DP-1"}}}}`)
	outputs, err := c.ListOutputs()
	require.NoError(t, err)
	require.Len(t, outputs, 2)
	assert.Equal(t, "DP-1", outputs[0].Name)
	assert.Equal(t, "HDMI-A-1", outputs[1].Name)
}

func TestListOutputsErrorReply(t *testing.T) {
	c, _ := fakeNiri(t, `{"Err":"nope"}`)
	_, err := c.ListOutputs()
	assert.ErrorContains(t, err, "nope")
}

func TestEventStream(t *testing.T) {
	c, requests := fakeNiri(t,
		`{"Ok":"Handled"}`,
		`{"WindowClosed":{"id":7}}`,
		`not json`,
		`{"UnknownEvent":{}}`,
		`{"WorkspaceActivated":{"id":3,"focused":true}}`,
	)
	stream, err := c.EventStream()
	require.NoError(t, err)
	assert.Equal(t, "\"EventStream\"\n", <-requests)

	var got []event.Event
	timeout := time.After(time.Second)
	for done := false; !done; {
		select {
		case ev, ok := <-stream:
			if !ok {
				done = true
				break
			}
			got = append(got, ev)
		case <-timeout:
			t.Fatal("event stream was not closed")
		}
	}

	require.Len(t, got, 2)
	closed, ok := got[0].(*event.WindowClosed)
	require.True(t, ok)
	assert.Equal(t, uint64(7), closed.ID)
	assert.Equal(t, "WorkspaceActivated", got[1].GetName())
}

func TestEventStreamErrorReply(t *testing.T) {
	c, _ := fakeNiri(t, `{"Err":"denied"}`)
	_, err := c.EventStream()
	assert.ErrorContains(t, err, "denied")
}

func TestStructToMap(t *testing.T) {
	type testAName struct {
		Name string
	}
	type testStruct struct {
		testAName
		Val int
	}
	ts := testStruct{testAName: testAName{Name: "test"}, Val: 42}
	m, err := structToMap(ts)
	assert.NoError(t, err)
	assert.NotContains(t, m, "Name")
	assert.Contains(t, m, "Val")
}

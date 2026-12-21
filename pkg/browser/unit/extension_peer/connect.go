package extension_peer

import (
	"github.com/coder/websocket"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/browser/firefox/types/message"
	"strings"
	"testing"
)

func Connect(
	t *testing.T,
	address string,
) *Extension {
	t.Helper()
	c, _, e := websocket.Dial(
		t.Context(),
		strings.Replace(address, "http://", "ws://", 1),
		nil,
	)
	assert.NoError(t, e)
	c.SetReadLimit(-1)
	result := &Extension{
		connection: c,
		replies:    map[string]*message.Reply{},
		withheld:   map[string]bool{},
	}
	t.Cleanup(result.Disconnect)
	go result.serve(t)

	return result
}

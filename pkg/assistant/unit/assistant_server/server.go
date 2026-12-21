package assistant_server

import (
	"github.com/coder/websocket"
	"net/http/httptest"
	"sync"
	"testing"
)

type Server struct {
	t            *testing.T
	mutex        sync.Mutex
	server       *httptest.Server
	refusal      int
	invalid      bool
	subscription int
	socket       *websocket.Conn
	identifier   uint64
	dialed       chan struct{}
	subscribed   chan struct{}
}

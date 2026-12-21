package mock_socket

import (
	"github.com/gorilla/websocket"
	"github.com/mattermost/mattermost/server/public/model"
	"net/http/httptest"
	"sync"
	"testing"
)

type Server struct {
	t          *testing.T
	server     *httptest.Server
	upgrader   websocket.Upgrader
	mutex      sync.Mutex
	connection *websocket.Conn
	connected  chan struct{}
	client     *model.WebSocketClient
}

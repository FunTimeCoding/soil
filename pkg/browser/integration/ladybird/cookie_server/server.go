package cookie_server

import (
	"net/http/httptest"
	"sync"
	"testing"
)

type Server struct {
	t      *testing.T
	server *httptest.Server
	mutex  sync.Mutex
	seen   []string
}

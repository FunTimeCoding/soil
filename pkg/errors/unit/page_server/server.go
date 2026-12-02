package page_server

import (
	"net/http/httptest"
	"sync"
)

type Server struct {
	*httptest.Server
	pages   []string
	mutex   sync.Mutex
	cursors []string
}

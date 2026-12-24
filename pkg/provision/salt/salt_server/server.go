package salt_server

import (
	"net/http/httptest"
	"sync"
)

type Server struct {
	*httptest.Server
	mutex    sync.Mutex
	password string
	logins   int
	valid    string
	seen     []string
	answers  map[string]string
	pending  []string
	accepted []string
	held     string
	function string
	hold     chan struct{}
	holding  chan struct{}
	gateway  int
	page     string
}

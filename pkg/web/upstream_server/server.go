package upstream_server

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

type Server struct {
	*httptest.Server
	t             *testing.T
	mutex         sync.Mutex
	statuses      []int
	answers       []string
	header        http.Header
	authorization string
	requests      []*http.Request
	bodies        []string
	opened        int
	secure        bool
}

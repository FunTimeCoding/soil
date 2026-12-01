package digest_server

import (
	"net/http/httptest"
	"sync"
)

type Server struct {
	*httptest.Server
	user       string
	password   string
	mutex      sync.Mutex
	nonce      string
	requests   int
	challenges int
}

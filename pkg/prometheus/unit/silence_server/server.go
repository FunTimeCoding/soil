package silence_server

import (
	"net/http/httptest"
	"sync"
)

type Server struct {
	*httptest.Server
	silences string
	mutex    sync.Mutex
	posted   []string
}

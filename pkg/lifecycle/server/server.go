package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/identity"
	"net"
	"net/http"
	"sync"
	"time"
)

type Server struct {
	Mux           *http.ServeMux
	http          *http.Server
	Setup         func(*http.ServeMux)
	middleware    []func(http.Handler) http.Handler
	identity      *identity.Tool
	release       func()
	Address       string
	listener      net.Listener
	protected     bool
	headerTimeout time.Duration
	writeTimeout  time.Duration
	shutdown      time.Duration
	certificate   string
	key           string
	profiling     bool
	verbose       bool
	stopping      chan struct{}
	stopped       sync.Once
	started       context.Context
}

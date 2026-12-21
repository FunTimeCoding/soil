package silent_server

import (
	"net"
	"sync"
)

type Server struct {
	listener    net.Listener
	mutex       sync.Mutex
	connections []net.Conn
	Port        int
}

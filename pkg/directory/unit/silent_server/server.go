package silent_server

import (
	"net"
	"testing"
)

type Server struct {
	t        *testing.T
	listener *net.TCPListener
}

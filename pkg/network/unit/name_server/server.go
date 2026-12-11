package name_server

import (
	"net"
	"testing"
)

type Server struct {
	t          *testing.T
	connection net.PacketConn
}

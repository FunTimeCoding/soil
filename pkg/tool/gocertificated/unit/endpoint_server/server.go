package endpoint_server

import (
	"crypto/tls"
	"net"
	"testing"
)

type Server struct {
	t           *testing.T
	listener    net.Listener
	certificate tls.Certificate
	upgrade     string
	refusal     string
}

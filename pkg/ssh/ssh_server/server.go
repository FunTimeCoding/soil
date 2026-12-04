package ssh_server

import (
	"golang.org/x/crypto/ssh"
	"net"
	"sync"
	"testing"
)

type Server struct {
	t             *testing.T
	listener      net.Listener
	configuration *ssh.ServerConfig
	mutex         sync.Mutex
	connections   []net.Conn
	group         sync.WaitGroup
	closed        sync.Once
	shell         func(ssh.Channel)
	Port          int
	Password      string
	HostKey       ssh.PublicKey
}

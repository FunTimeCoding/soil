package ssh_server

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"golang.org/x/crypto/ssh"
	"net"
)

func (s *Server) serveConnection(c net.Conn) {
	defer s.group.Done()
	_, channels, requests, e := ssh.NewServerConn(c, s.configuration)

	if e != nil {
		errors.LogClose(c)

		return
	}

	go ssh.DiscardRequests(requests)

	for n := range channels {
		if n.ChannelType() == "direct-tcpip" {
			s.group.Add(1)
			go s.serveForward(n)

			continue
		}

		if n.ChannelType() != "session" {
			errors.Log(
				n.Reject(ssh.UnknownChannelType, "session or forward only"),
			)

			continue
		}

		channel, channelRequests, f := n.Accept()

		if f != nil {
			continue
		}

		s.group.Add(1)
		go s.serveSession(channel, channelRequests)
	}
}

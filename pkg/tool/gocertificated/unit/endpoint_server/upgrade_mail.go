package endpoint_server

import (
	"bufio"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"net"
)

func (s *Server) upgradeMail(c net.Conn) bool {
	r := bufio.NewReader(c)

	if !say(c, "220 endpoint ready\r\n") || !hear(r) {
		return false
	}

	if s.refusal == constant.FixtureRefusalOffer {
		say(c, "250-endpoint\r\n250 SIZE 1024\r\n")

		return false
	}

	if !say(c, "250-endpoint\r\n250 STARTTLS\r\n") || !hear(r) {
		return false
	}

	if s.refusal == constant.FixtureRefusalAnswer {
		say(c, "454 TLS not available\r\n")

		return false
	}

	return say(c, "220 go ahead\r\n")
}

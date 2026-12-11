package endpoint_server

import (
	"io"
	"net"
)

func (s *Server) upgradeDatabase(c net.Conn) bool {
	request := make([]byte, 8)

	if _, e := io.ReadFull(c, request); e != nil {
		return false
	}

	if s.refusal != "" {
		say(c, "N")

		return false
	}

	return say(c, "S")
}

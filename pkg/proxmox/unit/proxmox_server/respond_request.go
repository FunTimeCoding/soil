package proxmox_server

import "github.com/funtimecoding/soil/pkg/strings/join"

func (s *Server) RespondRequest(
	method string,
	path string,
	line string,
	body string,
) {
	s.RespondMessage(join.Space(method, path), line, body)
}

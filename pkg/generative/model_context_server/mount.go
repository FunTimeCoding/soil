package model_context_server

import "github.com/funtimecoding/soil/pkg/face"

func (s *Server) Mount(d face.Mountable) {
	s.t.Helper()
	s.Serve(d.Mount)
	s.mounted = d
}

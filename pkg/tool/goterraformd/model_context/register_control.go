package model_context

import "github.com/funtimecoding/soil/pkg/provision/model_context"

func (s *Server) registerControl() {
	s.server.AddTool(
		model_context.StatusTool(),
		model_context.Status(s.service, s.reporter),
	)
	s.server.AddTool(
		model_context.PauseTool(),
		model_context.Pause(s.service, s.reporter),
	)
	s.server.AddTool(
		model_context.ResumeTool(),
		model_context.Resume(s.service, s.reporter),
	)
}

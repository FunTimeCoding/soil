package base

import "github.com/funtimecoding/soil/pkg/tool/goflightd/option"

func (s *Server) daemonOption() *option.Flight {
	result := option.New()
	result.LitePath = s.litePath
	result.Command = s.System.Run
	result.Stream = s.System.Stream
	result.Clock = s.clock

	return result
}

package base

import (
	"github.com/funtimecoding/soil/pkg/chat/face"
	"github.com/funtimecoding/soil/pkg/tool/gographd/option"
)

func (s *Server) daemonOption() *option.Server {
	result := option.New()
	result.Source = func() face.TeamsClient { return s.Source }

	return result
}

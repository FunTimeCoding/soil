package base

import (
	"github.com/funtimecoding/soil/pkg/sublime/face"
	"github.com/funtimecoding/soil/pkg/tool/gosublimed/option"
)

func (s *Server) daemonOption() *option.Sublime {
	result := option.New()
	result.Source = func() face.SublimeClient { return s.Source }

	return result
}

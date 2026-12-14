package base

import (
	"github.com/funtimecoding/soil/pkg/opnsense/face"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/option"
)

func (s *Server) daemonOption() *option.Opnsense {
	result := option.New()
	result.Source = func() face.OpnsenseClient { return s.source }

	return result
}

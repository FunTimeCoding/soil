package base

import (
	"github.com/funtimecoding/soil/pkg/iterm/face"
	"github.com/funtimecoding/soil/pkg/tool/goitermd/option"
)

func (s *Server) daemonOption() *option.Iterm {
	result := option.New()
	result.Source = func() face.ItermClient { return s.Source }
	result.KeyInterval = 0

	return result
}

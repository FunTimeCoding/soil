package base

import (
	"github.com/funtimecoding/soil/pkg/openbao/face"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/option"
)

func (s *Server) daemonOption() *option.Secret {
	result := option.New()
	result.Source = func() face.OpenbaoClient { return s.Source }

	return result
}

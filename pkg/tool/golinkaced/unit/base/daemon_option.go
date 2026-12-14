package base

import (
	"github.com/funtimecoding/soil/pkg/linkace/face"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/option"
)

func (s *Server) daemonOption() *option.LinkAce {
	result := option.New()
	result.Source = func() face.LinkAceClient { return s.Source }

	return result
}

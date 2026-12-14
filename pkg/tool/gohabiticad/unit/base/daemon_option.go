package base

import (
	"github.com/funtimecoding/soil/pkg/habitica/face"
	"github.com/funtimecoding/soil/pkg/tool/gohabiticad/option"
)

func (s *Server) daemonOption() *option.Habitica {
	result := option.New()
	result.Host = "habitica.test"
	result.Source = func() face.HabiticaClient { return s.Source }

	return result
}

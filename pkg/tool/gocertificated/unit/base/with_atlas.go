package base

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/face"
)

func (s *Server) WithAtlas(c *mock_client.Client) *Server {
	s.option.Atlas = func() face.Client { return c }

	return s
}

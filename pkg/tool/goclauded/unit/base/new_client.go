package base

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/client"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
)

func (s *Server) NewClient() *client.Client {
	return client.New(
		locator.New(webConstant.Localhost).Insecure().Port(s.ContextServer.Port),
		bearer.New(generativeConstant.ModelContextTestToken),
	)
}

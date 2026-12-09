package base

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/client"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
)

func (s *Server) SecurityClient() *client.Client {
	s.t.Helper()
	result := client.New(
		locator.New(webConstant.Localhost).Insecure().Port(s.Served().Port),
		bearer.New(generativeConstant.ModelContextTestToken),
	)
	s.t.Cleanup(result.Close)

	return result
}

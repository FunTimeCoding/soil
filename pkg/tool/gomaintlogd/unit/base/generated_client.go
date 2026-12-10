package base

import (
	"github.com/funtimecoding/soil/pkg/assert"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/generated/client"
	"github.com/funtimecoding/soil/pkg/web"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
)

func (s *Server) GeneratedClient() *client.ClientWithResponses {
	s.t.Helper()
	result, e := client.NewClientWithResponses(
		s.ContextServer.Address(webConstant.RootPath),
		client.WithHTTPClient(s.ContextServer.Client()),
		client.WithRequestEditorFn(
			web.BearerEditor(generativeConstant.ModelContextTestToken),
		),
	)
	assert.FatalOnError(s.t, e)

	return result
}

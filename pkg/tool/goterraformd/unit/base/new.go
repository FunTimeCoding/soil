package base

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/unit/service_tester"
	"github.com/prometheus/client_golang/prometheus"
	"testing"
)

func New(
	t *testing.T,
	c *mock_client.Client,
	o ...service_tester.Option,
) *Server {
	t.Helper()
	v := service_tester.New(t, c, o...)

	return &Server{
		Tester:   v,
		Registry: prometheus.NewRegistry(),
		served:   model_context_server.New(t, &v.Option.Web),
		t:        t,
	}
}

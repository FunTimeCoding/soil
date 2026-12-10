package cross_service_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/option"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/client"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/face"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/base"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"path/filepath"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()
	q := base.New(t)
	q.SkipUnreachable(t)
	o := option.New()
	o.LitePath = filepath.Join(t.TempDir(), "memory.db")
	o.Query = func() face.Client {
		return client.New(
			locator.New(webConstant.Localhost).Insecure().Port(
				q.ContextServer.Port,
			),
			bearer.New(generativeConstant.ModelContextTestToken),
		)
	}
	r := memory.New()
	v := daemon.New(o, logger.New(t.Context()), r)
	memoryServer := model_context_server.Mount(t, v, r)
	queryClient := q.ContextServer.Connect(t)
	memoryClient := memoryServer.Connect(t)
	t.Cleanup(
		func() {
			queryClient.Close()
			memoryClient.Close()
			v.Close()
		},
	)

	return &Tester{
		t:            t,
		QueryClient:  queryClient,
		MemoryClient: memoryClient,
		QueryServer:  q,
	}
}

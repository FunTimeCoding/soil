package outage_server

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/option"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/client/mock_client"
	goquerydConstant "github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/face"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"github.com/prometheus/client_golang/prometheus"
	"path/filepath"
	"testing"
)

func New(
	t *testing.T,
	r *memory.Memory,
) (*model_context_server.Server, func() error) {
	t.Helper()
	q := mock_client.New()
	q.Failure = outage_tester.RefusedDial()
	o := option.New()
	o.LitePath = filepath.Join(t.TempDir(), "memory.db")
	o.Query = func() face.Client { return q }
	o.ReferenceRoot = t.TempDir()
	o.Home = system.Home()
	result := model_context_server.New(t, &o.Web)
	d := daemon.New(
		t.Context(),
		o,
		logger.New(t.Context()),
		r,
		mock_recorder.New(),
		prometheus.NewRegistry(),
	)
	result.Mount(d)

	return result, outage_tester.New(t).Guard(
		d.Workers(),
		goquerydConstant.Identity.Name(),
	).Unavailable
}

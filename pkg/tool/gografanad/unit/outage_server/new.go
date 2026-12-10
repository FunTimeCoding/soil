package outage_server

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/constant"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/unit/base"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
)

func New(
	t *testing.T,
	r *memory.Memory,
) (*model_context_server.Server, func() error) {
	t.Helper()
	s := base.New(t)
	s.Reporter = r
	refused := outage_tester.RefusedDial()
	s.Client.Fail(s.Client.Dashboards, refused)
	s.Client.Fail(s.Client.Dashboard, refused)
	s.Client.Fail(s.Client.AccountName, refused)

	return s.Served(), outage_tester.New(t).Guard(
		s.Daemon().Workers(),
		constant.PeerName,
	).Unavailable
}

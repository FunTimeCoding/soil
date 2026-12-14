package outage_server

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
)

func New(
	t *testing.T,
	r *memory.Memory,
	peer string,
) (*model_context_server.Server, func() error) {
	t.Helper()
	o := service_tester.New(
		t,
		service_tester.WithReporter(r),
		service_tester.WithProject([]string{"ALFA"}),
	)

	switch peer {
	case constant.JiraPeer:
		o.Jira.Failure = outage_tester.RefusedDial()
	case constant.ConfluencePeer:
		o.Confluence.Failure = outage_tester.RefusedDial()
	}

	result := model_context_server.New(t, o.Web())
	d := o.Daemon()
	result.Mount(d)

	return result, outage_tester.New(t).Guard(d.Workers(), peer).Unavailable
}

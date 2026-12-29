package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/service_concern/concern"
	"github.com/funtimecoding/soil/pkg/service_concern/concern_report"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/client"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/option"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"github.com/prometheus/common/model"
	"testing"
	"time"
)

func TestConcernStatisticReadByClient(t *testing.T) {
	o := service_tester.New(t)
	d := o.Daemon()
	s := model_context_server.New(
		t,
		option.New(""),
		model_context_server.WithAuthentication(),
	)
	s.Serve(func(g *guard.Mux) { d.Mount(g) })
	defer s.Close()
	c := client.New(
		locator.New("localhost").Port(s.Port).Insecure(),
		bearer.New(generativeConstant.ModelContextTestToken),
	)
	defer c.Close()
	assert.NoError(t, c.Reachable(t.Context()))
	before, e := c.GetConcernStatistic(t.Context())
	assert.NoError(t, e)
	assert.Integer(t, 0, before.Cards)
	assert.False(t, before.Complete)
	o.SeedSamples(
		constant.ConcernQuery,
		model.Metric{"job": "alfa", "instance": "a:1", "kind": "old"},
	)
	r := concern_report.New()
	r.Add(concern.New("old", "one", "", time.Time{}, ""))
	r.Add(concern.New("old", "two", "", time.Time{}, ""))
	o.Concern.Seed("a:1", r)

	for _, w := range d.Workers() {
		if k, okay := w.(*operation_clock.Clock); okay &&
			k.Name() == constant.ConcernClock {
			k.Poll(t.Context())
		}
	}

	after, f := c.GetConcernStatistic(t.Context())
	assert.NoError(t, f)
	assert.Integer(t, 1, after.Cards)
	assert.True(t, after.Complete)
}

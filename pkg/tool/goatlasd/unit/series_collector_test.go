package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/metric/dependency_collector"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/metric/power_state_collector"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/power_state"
	"github.com/prometheus/client_golang/prometheus"
	"testing"
)

func TestPowerStateScrapeFailsWithItsRead(t *testing.T) {
	c := power_state_collector.New(
		func(context.Context) ([]*power_state.PowerState, error) {
			return nil, unexpected.Format("held")
		},
	)
	y := prometheus.NewRegistry()
	y.MustRegister(c)
	c.Start(t.Context())
	t.Cleanup(c.Close)
	_, e := y.Gather()
	assert.Error(t, e)
}

func TestDependencyScrapeFailsWithItsRead(t *testing.T) {
	c := dependency_collector.New(
		func(context.Context) ([]*dependency.Dependency, error) {
			return nil, unexpected.Format("held")
		},
	)
	y := prometheus.NewRegistry()
	y.MustRegister(c)
	c.Start(t.Context())
	t.Cleanup(c.Close)
	_, e := y.Gather()
	assert.Error(t, e)
}

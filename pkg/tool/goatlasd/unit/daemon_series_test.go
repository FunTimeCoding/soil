package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/metric/dependency_collector"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/metric/power_state_collector"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/base"
	"github.com/prometheus/client_golang/prometheus"
	"testing"
)

func TestDaemonRegistersItsStateSeries(t *testing.T) {
	y := base.New(t).DaemonRegistry()
	p := power_state_collector.New(nil)
	defer p.Close()
	d := dependency_collector.New(nil)
	defer d.Close()
	var held prometheus.AlreadyRegisteredError
	assert.True(t, errors.As(y.Register(p), &held))
	assert.True(t, errors.As(y.Register(d), &held))
}

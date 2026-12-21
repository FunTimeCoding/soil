package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/unit/observer_tester"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
)

func TestAlertmanagerOutageIsLeftToGuard(t *testing.T) {
	o := observer_tester.New(t)
	o.Alertmanager.Fail(outage_tester.RefusedDial())
	o.Observer.Poll(t.Context())
	o.Observer.Poll(t.Context())
	assert.Count(t, 0, o.Reporter.Events())
	_, e := o.Service.Record(t.Context())
	assert.True(t, unavailable.Is(e))
}

func TestAlertmanagerFaultIsCapturedOnce(t *testing.T) {
	o := observer_tester.New(t)
	o.Alertmanager.Fail(errors.Format("alertmanager answered", "garbage"))
	o.Observer.Poll(t.Context())
	assert.Count(t, 1, o.Reporter.Events())
}

package unit

import (
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/unit/service_tester"
	"testing"
)

func TestReconcileCancelledAfterMachineListStillWrites(t *testing.T) {
	o := service_tester.New(t, service_tester.WithNetbox())
	o.ReconcileFloor()
	x, cancel := context.WithCancel(t.Context())
	o.Netbox.MachineListHook = cancel
	p, e := o.Service().Reconcile(x, "alfa", false, true)
	assert.FatalOnError(t, e)
	assert.True(t, p.Written)
	assert.String(t, "active", *o.Netbox.UpdatedMachines["alfa"].Status)
}

func TestCancelledRefreshNeverReadsProxmox(t *testing.T) {
	o := service_tester.New(t)
	o.Populate()
	x, cancel := context.WithCancel(t.Context())
	cancel()
	samples := o.Service().Refresh(x)
	assert.Count(t, 1, samples)
	assert.True(t, errors.Is(samples[0].Failure, context.Canceled))
}

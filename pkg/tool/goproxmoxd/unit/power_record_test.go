package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/unit/service_tester"
	"testing"
)

func TestGuestMissingFromNetboxIsNamed(t *testing.T) {
	o := service_tester.New(t, service_tester.WithNetbox())
	o.Alfa().Hypervisor.AddMachine("alfa", 101, "alfa")
	o.Netbox.Failure = not_found.New("virtual machine", "alfa")
	p, e := o.Service().StopMachine(t.Context(), "alfa", 101, "")
	assert.FatalOnError(t, e)
	assert.String(t, "", p.Recorded)
	assert.String(t, "not in netbox", p.RecordFailure)
}

func TestUnreachableNetboxNeverHoldsGuestPowerBack(t *testing.T) {
	o := service_tester.New(t, service_tester.WithNetbox())
	o.Alfa().Hypervisor.AddMachine("alfa", 101, "alfa")
	o.Netbox.Failure = unavailable.Format("netbox restarting")
	p, e := o.Service().StartMachine(t.Context(), "alfa", 101, "")
	assert.FatalOnError(t, e)
	assert.StringContains(t, "start", p.Identifier)
	assert.String(t, "netbox unreachable", p.RecordFailure)
}

func TestStartToolNamesRecordedStatus(t *testing.T) {
	s := base.New(t, service_tester.WithNetbox())
	s.Alfa().Hypervisor.AddMachine("alfa", 101, "alfa")
	result := s.Tools().MustCallTool(
		constant.StartMachine,
		map[string]any{"identifier": 101, "node": "alfa"},
	)
	assert.StringContains(t, `"recorded_status": "active"`, result)
	assert.StringContains(t, `"task_id"`, result)
}

func TestStartRouteCarriesRecordedStatus(t *testing.T) {
	s := base.New(t, service_tester.WithNetbox())
	s.Alfa().Hypervisor.AddMachine("alfa", 101, "alfa")
	r, e := s.ProxmoxClient().StartMachine(
		t.Context(),
		101,
		&client.StartMachineParams{Instance: new("alfa"), Node: new("alfa")},
	)
	assert.FatalOnError(t, e)
	assert.String(t, "active", *r.RecordedStatus)
	assert.Nil(t, r.RecordFailure)
}

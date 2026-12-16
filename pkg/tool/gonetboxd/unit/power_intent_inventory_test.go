package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/unit/service_tester"
	"testing"
)

func TestPowerIntentServiceKeepsActiveHosts(t *testing.T) {
	o := service_tester.New(t)
	service_tester.SeedIntentHosts(o.Source)
	i, e := o.Service().
		WithPowerIntent().
		AnsibleInventory(t.Context(), constant.AnsibleField, "", "")
	assert.FatalOnError(t, e)
	assert.String(
		t,
		`all:
    children:
        echo:
            hosts:
                alfa: {}
                charlie: {}
`,
		i.Markup(),
	)
	machines, e := o.Source.VirtualMachines(t.Context())
	assert.FatalOnError(t, e)
	assert.Count(t, 2, machines)
	assert.String(t, "bravo", machines[1].Name)
	devices, e := o.Source.Devices(t.Context())
	assert.FatalOnError(t, e)
	assert.Count(t, 2, devices)
	assert.String(t, "delta", devices[1].Name)
}

func TestPowerIntentDaemonKeepsActiveHosts(t *testing.T) {
	s := base.New(t, service_tester.WithPowerIntent())
	service_tester.SeedIntentHosts(s.Source)
	response, e := s.GeneratedClient().GetAnsibleInventoryWithResponse(
		context.Background(),
		&client.GetAnsibleInventoryParams{},
	)
	assert.FatalOnError(t, e)
	assert.String(
		t,
		`all:
    children:
        echo:
            hosts:
                alfa: {}
                charlie: {}
`,
		string(response.Body),
	)
}

func TestInventoryKeepsEveryHost(t *testing.T) {
	o := service_tester.New(t)
	service_tester.SeedIntentHosts(o.Source)
	i, e := o.Service().AnsibleInventory(
		t.Context(),
		constant.AnsibleField,
		"",
		"",
	)
	assert.FatalOnError(t, e)
	assert.String(
		t,
		`all:
    children:
        echo:
            hosts:
                alfa: {}
                bravo: {}
                charlie: {}
                delta: {}
`,
		i.Markup(),
	)
}

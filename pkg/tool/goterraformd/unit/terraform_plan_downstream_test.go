package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/provision/types/host_event"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/external/terraform_plan"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/unit/service_tester"
	"testing"
)

func TestHostEventsFromPlan(t *testing.T) {
	p := service_tester.Plan()
	assert.Any(
		t,
		[]*host_event.Event{
			host_event.New("alfa", "update"),
			host_event.New("bravo", "update"),
			host_event.New("foxtrot", "delete"),
			host_event.New("golf", "replace"),
			host_event.New("hotel", "update"),
			host_event.New("lima", "update"),
		},
		terraform_plan.Downstream(p, constant.HostAttribute).Hosts,
	)
}

func TestPlanAddressesSkipReadsAndNoOps(t *testing.T) {
	assert.Strings(
		t,
		[]string{
			"module.storage.example_disk.charlie",
			"example_network.delta",
			"module.compute.proxmox_download_file.image",
			"example_role.echo",
			"module.compute.proxmox_virtual_environment_vm.golf",
			"module.compute.example_disk.juliett",
			"module.compute.example_disk.kilo",
			"module.compute.proxmox_virtual_environment_vm.foxtrot",
		},
		terraform_plan.Downstream(
			service_tester.Plan(),
			constant.HostAttribute,
		).Addresses,
	)
}

func TestEmptyPlanHasNoHosts(t *testing.T) {
	assert.Any(
		t,
		[]*host_event.Event{},
		terraform_plan.Downstream(terraform_plan.New(), constant.HostAttribute).Hosts,
	)
}

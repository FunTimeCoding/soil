package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/netbox/ansible_inventory"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
	"testing"
)

func TestAnsibleInventoryGroupsHostsByField(t *testing.T) {
	m := netbox.NewVirtualMachineWithDefaults()
	m.SetName("alfa")
	m.SetCustomFields(
		map[string]any{"ansible_playbook": []any{"echo", "foxtrot"}},
	)
	m.SetPrimaryIp4(
		*netbox.NewBriefIPAddress(
			"192.168.0.5/24",
			"192.168.0.5/24",
			netbox.BriefIPAddressFamily{},
			1,
			nil,
			"",
		),
	)
	d := netbox.NewDeviceWithDefaults()
	d.SetName("bravo")
	d.SetCustomFields(map[string]any{"ansible_playbook": []any{"echo"}})
	unmanaged := netbox.NewVirtualMachineWithDefaults()
	unmanaged.SetName("charlie")
	assert.String(
		t,
		`all:
    children:
        echo:
            hosts:
                alfa:
                    ansible_host: 192.168.0.5
                bravo: {}
        foxtrot:
            hosts:
                alfa:
                    ansible_host: 192.168.0.5
`,
		ansible_inventory.New(
			"ansible_playbook",
			map[string]string{},
			[]*virtual_machine.Machine{
				virtual_machine.New(m),
				virtual_machine.New(unmanaged),
			},
			[]*device.Device{device.New(d)},
		).Markup(),
	)
}

func TestAnsibleInventoryGroupsHostsBySelectionValue(t *testing.T) {
	m := netbox.NewVirtualMachineWithDefaults()
	m.SetName("alfa")
	m.SetCustomFields(
		map[string]any{
			"ansible_playbook": []any{
				map[string]any{"value": "echo", "label": "Echo"},
				map[string]any{"value": "foxtrot", "label": "Foxtrot"},
			},
		},
	)
	d := netbox.NewDeviceWithDefaults()
	d.SetName("bravo")
	d.SetCustomFields(
		map[string]any{
			"ansible_playbook": []any{map[string]any{"label": "Echo"}},
		},
	)
	assert.String(
		t,
		`all:
    children:
        echo:
            hosts:
                alfa: {}
        foxtrot:
            hosts:
                alfa: {}
`,
		ansible_inventory.New(
			"ansible_playbook",
			map[string]string{},
			[]*virtual_machine.Machine{virtual_machine.New(m)},
			[]*device.Device{device.New(d)},
		).Markup(),
	)
}

func TestAnsibleInventoryCarriesContextVariables(t *testing.T) {
	m := netbox.NewVirtualMachineWithDefaults()
	m.SetName("alfa")
	m.SetCustomFields(map[string]any{"ansible_playbook": []any{"echo"}})
	m.SetPrimaryIp4(
		*netbox.NewBriefIPAddress(
			"192.168.0.5/24",
			"192.168.0.5/24",
			netbox.BriefIPAddressFamily{},
			1,
			nil,
			"",
		),
	)
	m.SetConfigContext(
		map[string]any{
			"ansible": map[string]any{
				"ansible_port": 2200,
				"listen_port":  8080,
			},
			"backup": map[string]any{"ansible_port": 22},
		},
	)
	d := netbox.NewDeviceWithDefaults()
	d.SetName("bravo")
	d.SetCustomFields(map[string]any{"ansible_playbook": []any{"echo"}})
	d.SetPrimaryIp4(
		*netbox.NewBriefIPAddress(
			"192.168.0.6/24",
			"192.168.0.6/24",
			netbox.BriefIPAddressFamily{},
			2,
			nil,
			"",
		),
	)
	d.SetConfigContext(
		map[string]any{
			"ansible": map[string]any{"ansible_host": "bravo.example"},
		},
	)
	assert.String(
		t,
		`all:
    children:
        echo:
            hosts:
                alfa:
                    ansible_host: 192.168.0.5
                    ansible_port: 2200
                    listen_port: 8080
                bravo:
                    ansible_host: bravo.example
`,
		ansible_inventory.New(
			"ansible_playbook",
			map[string]string{},
			[]*virtual_machine.Machine{virtual_machine.New(m)},
			[]*device.Device{device.New(d)},
		).Markup(),
	)
}

func TestAnsibleInventoryDialsTunnelAddress(t *testing.T) {
	d := netbox.NewDeviceWithDefaults()
	d.SetName("alfa")
	d.SetCustomFields(map[string]any{"ansible_playbook": []any{"echo"}})
	d.SetPrimaryIp4(
		*netbox.NewBriefIPAddress(
			"203.0.113.5/32",
			"203.0.113.5/32",
			netbox.BriefIPAddressFamily{},
			1,
			nil,
			"",
		),
	)
	e := netbox.NewDeviceWithDefaults()
	e.SetName("bravo")
	e.SetCustomFields(map[string]any{"ansible_playbook": []any{"echo"}})
	e.SetPrimaryIp4(
		*netbox.NewBriefIPAddress(
			"192.168.0.6/24",
			"192.168.0.6/24",
			netbox.BriefIPAddressFamily{},
			2,
			nil,
			"",
		),
	)
	assert.String(
		t,
		`all:
    children:
        echo:
            hosts:
                alfa:
                    ansible_host: 198.51.100.1
                bravo:
                    ansible_host: 192.168.0.6
`,
		ansible_inventory.New(
			"ansible_playbook",
			map[string]string{"alfa": "198.51.100.1"},
			[]*virtual_machine.Machine{},
			[]*device.Device{device.New(d), device.New(e)},
		).Markup(),
	)
}

func TestAnsibleInventoryContextOverridesTunnelAddress(t *testing.T) {
	d := netbox.NewDeviceWithDefaults()
	d.SetName("alfa")
	d.SetCustomFields(map[string]any{"ansible_playbook": []any{"echo"}})
	d.SetConfigContext(
		map[string]any{
			"ansible": map[string]any{"ansible_host": "alfa.example"},
		},
	)
	assert.String(
		t,
		`all:
    children:
        echo:
            hosts:
                alfa:
                    ansible_host: alfa.example
`,
		ansible_inventory.New(
			"ansible_playbook",
			map[string]string{"alfa": "198.51.100.1"},
			[]*virtual_machine.Machine{},
			[]*device.Device{device.New(d)},
		).Markup(),
	)
}

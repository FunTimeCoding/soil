package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/interface_list"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/netbox/types/network_definition"
	"github.com/funtimecoding/soil/pkg/netbox/unit/netbox_tester"
	"testing"
)

func TestInterfaceListInterface(t *testing.T) {
	i := netbox_tester.VirtualInterface()
	assert.Any(t, i, interface_list.List{i}.Interface(constant.Eth0))
}

func TestInterfaceListInterfaceMissesUnknown(t *testing.T) {
	var expected *network.Interface
	assert.Any(
		t,
		expected,
		interface_list.List{netbox_tester.VirtualInterface()}.Interface(
			constant.Eth1,
		),
	)
}

func TestInterfaceListDeletable(t *testing.T) {
	assert.Any(
		t,
		interface_list.List{{Name: "eth1"}},
		interface_list.List{{Name: constant.Eth1}}.Deletable(
			[]*network_definition.Definition{{Name: constant.Eth0}},
		),
	)
}

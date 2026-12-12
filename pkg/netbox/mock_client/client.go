package mock_client

import (
	"github.com/funtimecoding/soil/pkg/failure"
	"github.com/funtimecoding/soil/pkg/netbox/choice_set"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_context"
	"github.com/funtimecoding/soil/pkg/netbox/custom_field"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/device_role"
	"github.com/funtimecoding/soil/pkg/netbox/device_type"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/netbox/power_outlet"
	"github.com/funtimecoding/soil/pkg/netbox/power_port"
	"github.com/funtimecoding/soil/pkg/netbox/rack"
	"github.com/funtimecoding/soil/pkg/netbox/service"
	"github.com/funtimecoding/soil/pkg/netbox/site"
	"github.com/funtimecoding/soil/pkg/netbox/tenant"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel_termination"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_disk"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
)

type Client struct {
	identifier int64
	devices    []*device.Device
	machines   []*virtual_machine.Machine
	roles      []*device_role.Role
	types      []*device_type.Type
	sites      []*site.Site
	racks      []*rack.Rack
	tenants    []*tenant.Tenant
	interfaces map[int64][]*network.Interface
	outlets    map[int64][]*power_outlet.Outlet
	ports      map[int64][]*power_port.Port
	disks      map[int64][]*virtual_disk.Disk
	contexts   []*configuration_context.Context
	sets       []*choice_set.Set
	fields     []*custom_field.Field
	tunnels    []*tunnel_termination.Termination
	addresses  map[string][]*internet_address.Address
	services   []*service.Service
	calls      []string
	failures   *failure.Failure
	Failure    error
	Closed     int
	Forgotten  int
}

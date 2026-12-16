package mock_client

import "github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"

type Client struct {
	DeviceList          []*client.Device
	VirtualMachineList  []*client.VirtualMachine
	PhysicalAddressList []client.PhysicalAddressOwner
	AddressList         []*client.Address
	PowerOutletList     []*client.PowerOutlet
	EthernetPower       *client.EthernetPowerRequest
	Failure             error
	Closed              int
	Updated             map[string]client.UpdateDeviceRequest
	UpdatedMachines     map[string]client.UpdateVirtualMachineRequest
	UpdatedRoles        map[string]client.UpdateDeviceRoleRequest
	ServiceList         []*client.Service
	CreatedServices     []client.CreateServiceRequest
	UpdatedServices     map[int64]client.UpdateServiceRequest
	UpdatedAddresses    map[int64]client.UpdateAddressRequest
	CreatedFields       []client.CreateCustomFieldRequest
	ListedServices      []string
	MachineListHook     func()
}

package mock_client

import "github.com/funtimecoding/soil/pkg/netbox/generated/client"

func setProtocol(
	v *netbox.Service,
	protocol string,
) {
	value := netbox.ServiceProtocolValue(protocol)
	v.SetProtocol(netbox.ServiceProtocol{Value: &value})
}

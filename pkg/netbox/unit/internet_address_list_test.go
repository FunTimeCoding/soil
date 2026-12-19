package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address_list"
	"github.com/funtimecoding/soil/pkg/netbox/unit/netbox_tester"
	"net"
	"testing"
)

func TestInternetAddressListAddress(t *testing.T) {
	ip, _, e := net.ParseCIDR(constant.FixtureAddress)
	assert.FatalOnError(t, e)
	a := netbox_tester.Address()
	assert.Any(t, a, internet_address_list.List{a}.Address(ip))
}

func TestInternetAddressListAddressMissesUnknown(t *testing.T) {
	var expected *internet_address.Address
	assert.Any(
		t,
		expected,
		internet_address_list.List{netbox_tester.Address()}.Address(
			net.ParseIP("192.168.0.2"),
		),
	)
}

func TestInternetAddressListFirstUnused(t *testing.T) {
	_, n, e := net.ParseCIDR(constant.FixtureAddress)
	assert.FatalOnError(t, e)
	assert.String(
		t,
		"192.168.0.2",
		internet_address_list.List{netbox_tester.Address()}.FirstUnused(n).
			String(),
	)
}

func TestInternetAddressListFilterSubnet(t *testing.T) {
	_, n, e := net.ParseCIDR(constant.FixtureAddress)
	assert.FatalOnError(t, e)
	inside := netbox_tester.Address()
	outside := internet_address.New(&netbox.IPAddress{Display: "10.0.0.1/8"})
	assert.Any(
		t,
		internet_address_list.List{inside},
		internet_address_list.List{inside, outside}.FilterSubnet(n),
	)
}

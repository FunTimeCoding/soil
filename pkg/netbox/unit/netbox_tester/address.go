package netbox_tester

import (
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
)

func Address() *internet_address.Address {
	return internet_address.New(
		&netbox.IPAddress{Display: constant.FixtureAddress},
	)
}

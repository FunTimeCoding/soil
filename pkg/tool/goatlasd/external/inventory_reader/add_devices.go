package inventory_reader

import (
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/domain/host_index"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
)

func addDevices(
	i *host_index.Index,
	devices []*client.Device,
) {
	for _, d := range devices {
		i.Add(
			host.New(
				netboxConstant.DeviceAddress,
				d.Identifier,
				d.Name,
			).WithStatus(d.Status),
			text(d.PrimaryAddress),
		)
	}
}

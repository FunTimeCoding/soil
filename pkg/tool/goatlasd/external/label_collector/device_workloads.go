package label_collector

import (
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
	"time"
)

func deviceWorkloads(
	devices []*client.Device,
	observeTime time.Time,
) []*workload.Workload {
	var result []*workload.Workload

	for _, d := range devices {
		for _, name := range ServiceNames(d.Labels) {
			result = append(
				result,
				workload.New(
					constant.SourceNetbox,
					constant.KindService,
					"",
					name,
					*host.New(
						netboxConstant.DeviceAddress,
						d.Identifier,
						d.Name,
					),
					observeTime,
				),
			)
		}
	}

	return result
}

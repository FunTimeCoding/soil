package label_collector

import (
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
	"time"
)

func virtualWorkloads(
	machines []*client.VirtualMachine,
	observeTime time.Time,
) []*workload.Workload {
	var result []*workload.Workload

	for _, m := range machines {
		for _, name := range ServiceNames(m.Labels) {
			result = append(
				result,
				workload.New(
					constant.SourceNetbox,
					constant.KindService,
					"",
					name,
					*host.New(
						netboxConstant.VirtualMachineAddress,
						m.Identifier,
						m.Name,
					),
					observeTime,
				),
			)
		}
	}

	return result
}

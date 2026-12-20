package host_index_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/domain/host_index"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"
)

func NewIndex() *host_index.Index {
	result := host_index.New()
	result.Add(host.New("dcim.device", 41, "delta"), "198.51.100.8/24")
	result.Add(
		host.New(
			"virtualization.virtualmachine",
			2,
			constant.FixtureVirtualMachineNode,
		),
		"",
	)
	result.AddHardware(
		"02:aa:bb:cc:dd:08",
		host.New("dcim.device", 41, "delta"),
	)
	result.AddHardware(
		"02:aa:bb:cc:dd:04",
		host.New(
			"virtualization.virtualmachine",
			2,
			constant.FixtureVirtualMachineNode,
		),
	)

	return result
}

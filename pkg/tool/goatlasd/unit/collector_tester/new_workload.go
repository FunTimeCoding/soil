package collector_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"
	"time"
)

func NewWorkload(
	source string,
	name string,
) *workload.Workload {
	return workload.New(
		source,
		constant.KindService,
		constant.FixtureScope,
		name,
		*host.New(
			constant.FixtureDeviceNode,
			constant.FixtureHostIdentifier,
			constant.FixtureDeviceNode,
		),
		time.Now(),
	)
}

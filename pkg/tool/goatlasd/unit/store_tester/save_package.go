package store_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"
	"time"
)

func (o *Tester) SavePackage(
	name string,
	packageName string,
	version string,
	seenAt time.Time,
) {
	o.t.Helper()
	assert.FatalOnError(
		o.t,
		o.Store.SaveWorkload(
			workload.NewPackage(
				constant.SourceOutpost,
				constant.KindService,
				constant.FixtureScope,
				name,
				packageName,
				version,
				*host.New(
					constant.FixtureDeviceNode,
					1,
					constant.FixtureDeviceNode,
				),
				seenAt,
			),
		),
	)
}

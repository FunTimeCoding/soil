package host_page

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/web/component"
)

func Summary(
	kind string,
	placements int,
	sightings int,
) []string {
	return []string{
		component.HostLabel(kind),
		component.Counted(
			placements,
			constant.WorkloadWord,
			constant.WorkloadsWord,
		),
		component.Counted(sightings, constant.LeaseWord, constant.LeasesWord),
	}
}

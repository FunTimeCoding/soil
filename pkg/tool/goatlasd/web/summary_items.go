package web

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/store/result"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/web/component"
)

func (*Server) summaryItems(
	places []*result.Host,
	unclaimed int,
) []string {
	placements := 0

	for _, p := range places {
		placements += p.Count
	}

	return []string{
		component.Counted(len(places), constant.HostWord, constant.HostsWord),
		component.Counted(
			placements,
			constant.WorkloadWord,
			constant.WorkloadsWord,
		),
		fmt.Sprintf(constant.UnclaimedSummary, unclaimed),
	}
}

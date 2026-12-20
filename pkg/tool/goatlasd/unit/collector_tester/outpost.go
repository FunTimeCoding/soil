package collector_tester

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/external/outpost_collector"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/target"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/peer_tester"
	"github.com/funtimecoding/soil/pkg/tool/gooutpostd/client/mock_client"
)

func (o *Tester) Outpost(clients ...*mock_client.Client) *outpost_collector.Collector {
	o.t.Helper()
	var targets []*target.Target

	for i, c := range clients {
		targets = append(
			targets,
			target.New(
				constant.FixtureOutpostNames[i],
				c,
				peer_tester.NewGuard(o.t, c),
			),
		)
	}

	return outpost_collector.New(targets, logger.New(o.t.Context()))
}

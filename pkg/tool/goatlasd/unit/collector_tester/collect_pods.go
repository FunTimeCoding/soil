package collector_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/mock_client"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/external/pod_collector"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/host_index_tester"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/peer_tester"
)

func (o *Tester) CollectPods(f *mock_client.Client) []*workload.Workload {
	o.t.Helper()
	result, e := pod_collector.New(
		f,
		peer_tester.NewGuard(o.t, f),
		logger.New(o.t.Context()),
	).Collect(
		o.t.Context(),
		host_index_tester.NewIndex(),
	)
	assert.FatalOnError(o.t, e)

	return result
}

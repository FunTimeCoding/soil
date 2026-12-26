package collector_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/mock_client"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/external/listener_collector"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/certificate_endpoint"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/peer_tester"
)

func (o *Tester) CollectListeners(
	f *mock_client.Client,
) []*certificate_endpoint.Endpoint {
	o.t.Helper()
	result, e := listener_collector.New(
		f,
		peer_tester.NewGuard(o.t, f),
		logger.New(o.t.Context()),
	).Collect(o.t.Context())
	assert.NoError(o.t, e)

	return result
}

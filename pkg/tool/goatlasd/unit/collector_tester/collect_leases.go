package collector_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/collector/dhcp"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/host_index_tester"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/peer_tester"
	"github.com/funtimecoding/soil/pkg/tool/gopnsensed/client/mock_client"
)

func (o *Tester) CollectLeases(f *mock_client.Client) []*lease.Lease {
	o.t.Helper()
	result, e := dhcp.New(f, peer_tester.NewGuard(o.t, f)).Collect(
		context.Background(),
		host_index_tester.NewIndex(),
	)
	assert.FatalOnError(o.t, e)

	return result
}

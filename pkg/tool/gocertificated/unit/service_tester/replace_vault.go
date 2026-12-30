package service_tester

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/client/mock_client"
)

func (o *Tester) ReplaceVault(c *mock_client.Client) {
	o.t.Helper()
	g := peer.New(
		constant.VaultPeer,
		c.Address(),
		c,
		logger.New(o.t.Context()),
		o.Reporter,
	)
	o.t.Cleanup(g.Close)
	o.Service().WithVault(c, g, constant.FixtureClusterAuthority)
}

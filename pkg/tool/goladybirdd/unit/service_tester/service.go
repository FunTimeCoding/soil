package service_tester

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/external/navigation_tracker"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/service/browser"
	"time"
)

func (o *Tester) Service() *browser.Service {
	o.t.Helper()

	if o.service == nil {
		g := peer.New(
			constant.LadybirdPeer,
			o.Client.Address(),
			o.Client,
			logger.New(o.t.Context()),
			o.Reporter,
		)
		o.t.Cleanup(g.Close)
		w := navigation_tracker.New(50*time.Millisecond, 300*time.Millisecond)
		o.Client.Listen(w.Observe)
		k := peer.New(
			constant.CredentialPeer,
			o.Credential.Address(),
			o.Credential,
			logger.New(o.t.Context()),
			o.Reporter,
		)
		o.t.Cleanup(k.Close)
		o.service = browser.New(o.Client, g, w, o.t.TempDir()).WithCredential(
			o.Credential,
			k,
			constant.FixtureSecret,
		)
	}

	return o.service
}

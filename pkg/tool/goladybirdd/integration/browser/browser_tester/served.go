package browser_tester

import (
	"github.com/funtimecoding/soil/pkg/browser/face"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/ladybird_option"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/client/mock_client"
	credentialFace "github.com/funtimecoding/soil/pkg/tool/gocredentiald/face"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/option"
	"path/filepath"
)

func (b *Tester) Served(
	k *mock_client.Client,
	r *memory.Memory,
) *model_context_server.Server {
	b.t.Helper()

	if b.served == nil {
		o := option.New()
		o.ProfilePath = ""
		o.DownloadDirectory = b.t.TempDir()
		o.LitePath = filepath.Join(b.t.TempDir(), "goladybirdd.sqlite")
		o.CleanDelay = constant.FixtureCleanDelay
		launch := o.Client
		o.Client = func(p *ladybird_option.Option) face.LadybirdClient {
			c := launch(p)
			b.tree = c.Tree
			b.typing = c.Type
			b.create = c.CreateTab
			b.close = c.CloseTab

			return c
		}
		o.Credential = func() credentialFace.Client { return k }
		b.served = model_context_server.New(b.t, &o.Web)
		d := daemon.New(
			b.t.Context(),
			o,
			logger.New(b.t.Context()),
			r,
			mock_recorder.New(),
		)

		for _, w := range d.Workers() {
			w.Start(b.t.Context())
		}

		b.served.Mount(d)
	}

	return b.served
}

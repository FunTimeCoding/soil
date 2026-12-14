package browser_tester

import (
	"github.com/funtimecoding/soil/pkg/browser/face"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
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
		o.Client = func(events func(*message.Reply)) face.LadybirdClient {
			c := launch(events)
			b.tree = c.Tree
			b.typing = c.Type
			b.create = c.CreateTab
			b.close = c.CloseTab

			return c
		}
		o.Credential = func() credentialFace.Client { return k }
		b.served = model_context_server.New(b.t, &o.Web)
		d := daemon.New(o, logger.New(b.t.Context()), r, mock_recorder.New())
		b.t.Cleanup(d.Close)

		for _, w := range d.Workers() {
			w.Start()
		}

		b.served.Mount(d)
	}

	return b.served
}

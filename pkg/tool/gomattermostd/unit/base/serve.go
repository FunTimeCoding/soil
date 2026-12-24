package base

import (
	chat "github.com/funtimecoding/soil/pkg/chat/face"
	"github.com/funtimecoding/soil/pkg/chat/mattermost_client_tester"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/face"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/option"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/unit/worker_tester"
	"net/http"
	"path/filepath"
	"testing"
)

func serve(
	t *testing.T,
	configure func(*http.ServeMux),
	claude *base.Server,
) *Server {
	t.Helper()
	upstream := mattermost_client_tester.New(t, configure)
	r := memory.New()
	o := option.New()
	o.LitePath = filepath.Join(t.TempDir(), "mattermost.db")
	o.Mattermost = func() chat.MattermostClient { return upstream.NewClient() }

	if claude != nil {
		o.Connector = func() face.Client { return claude.NewClient() }
	}

	s := model_context_server.New(t, &o.Web)
	d := daemon.New(
		t.Context(),
		o,
		logger.New(t.Context()),
		r,
		mock_recorder.New(),
	)
	s.Mount(d)

	return &Server{
		Upstream:      upstream,
		Store:         worker_tester.New(t).FileStore(o.LitePath),
		Reporter:      r,
		ContextServer: s,
		t:             t,
	}
}

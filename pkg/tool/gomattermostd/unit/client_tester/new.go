package client_tester

import (
	"github.com/funtimecoding/soil/pkg/chat/face"
	"github.com/funtimecoding/soil/pkg/chat/mattermost"
	"github.com/funtimecoding/soil/pkg/chat/mattermost_client_tester"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/client"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/web"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"github.com/mattermost/mattermost/server/public/model"
	"net/http"
	"testing"
)

func New(
	t *testing.T,
	configure func(*http.ServeMux),
) *Tester {
	t.Helper()
	upstream := mattermost_client_tester.New(
		t,
		func(m *http.ServeMux) {
			m.HandleFunc(
				"/api/v4/teams/name/tango",
				func(
					w http.ResponseWriter,
					q *http.Request,
				) {
					web.Encode(w, &model.Team{Id: "tango", Name: "tango"})
				},
			)
			configure(m)
		},
		mattermost.WithTeam("tango"),
	)
	s := model_context_server.Mount(
		t,
		service_tester.New(
			t,
			service_tester.WithMattermost(
				func() face.MattermostClient { return upstream.NewClient() },
			),
		).Daemon(),
		memory.New(),
	)
	c := client.New(
		locator.New(webConstant.Localhost).Port(s.Port).Insecure(),
		bearer.New(generativeConstant.ModelContextTestToken),
	)
	t.Cleanup(c.Close)

	return &Tester{t: t, Client: c}
}

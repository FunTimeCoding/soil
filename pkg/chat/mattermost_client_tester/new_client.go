package mattermost_client_tester

import (
	"github.com/funtimecoding/soil/pkg/chat/mattermost"
	"github.com/funtimecoding/soil/pkg/web"
)

func (t *Tester) NewClient() *mattermost.Client {
	return mattermost.New(
		append(
			[]mattermost.Option{
				mattermost.WithHost(web.TrimScheme(t.server.URL)),
				mattermost.WithToken("test-token"),
				mattermost.WithInsecure(),
			},
			t.options...,
		)...,
	)
}

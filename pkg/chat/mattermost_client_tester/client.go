package mattermost_client_tester

import "github.com/funtimecoding/soil/pkg/chat/mattermost"

func (t *Tester) Client() *mattermost.Client {
	t.building.Do(
		func() {
			t.client = t.NewClient()
			t.t.Cleanup(t.client.Close)
		},
	)

	return t.client
}

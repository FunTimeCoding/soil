package mattermost_client_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/chat/mattermost"
)

func (t *Tester) Connected() *mattermost.Client {
	t.t.Helper()
	result := t.Client()
	t.connecting.Do(
		func() { assert.NoError(t.t, result.RefreshSocket(t.t.Context())) },
	)

	return result
}

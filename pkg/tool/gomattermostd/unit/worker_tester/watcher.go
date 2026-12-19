package worker_tester

import (
	"github.com/funtimecoding/soil/pkg/chat/mattermost/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/worker/socket_watcher"
)

type Watcher struct {
	Watcher *socket_watcher.Watcher
	Store   *store.Store
	Client  *mock_client.Client
}

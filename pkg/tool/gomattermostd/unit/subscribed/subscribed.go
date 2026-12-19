package subscribed

import (
	chat "github.com/funtimecoding/soil/pkg/chat/mattermost/mock_client"
	goclauded "github.com/funtimecoding/soil/pkg/tool/goclauded/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/service"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/worker/socket_watcher"
	"testing"
)

type Subscribed struct {
	t          *testing.T
	Service    *service.Service
	Watcher    *socket_watcher.Watcher
	Mattermost *chat.Client
	Roster     *goclauded.Client
}

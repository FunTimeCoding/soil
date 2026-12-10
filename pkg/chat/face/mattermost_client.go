package face

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

type MattermostClient interface {
	MattermostChannelClient
	MattermostUserClient
	MattermostFileClient
	MattermostDialogClient
	MattermostPostingClient
	MattermostPostReadingClient
	Close()
	Configuration(x context.Context) (map[string]string, error)
	Host() string
	MustConfiguration(x context.Context) map[string]string
	MustRefreshSocket(x context.Context)
	Reachable(x context.Context) error
	RefreshSocket(x context.Context) error
	WebSocket() *model.WebSocketClient
}

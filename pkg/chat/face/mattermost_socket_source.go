package face

import "github.com/mattermost/mattermost/server/public/model"

type MattermostSocketSource interface {
	Connect() error
	WebSocket() *model.WebSocketClient
}

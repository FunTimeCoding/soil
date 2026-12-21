package mattermost

import (
	"github.com/funtimecoding/soil/pkg/chat/mattermost/user_map"
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
	"github.com/mattermost/mattermost/server/public/model"
	"sync"
	"time"
)

type Client struct {
	host        string
	insecure    bool
	token       string
	teamName    string
	channelName string
	keepAlive   time.Duration
	client      *model.Client4
	team        *model.Team
	channel     *model.Channel
	webSocket   *model.WebSocketClient
	stopPing    chan struct{}
	closed      bool
	socketMutex sync.Mutex
	defaults    sync.Mutex
	meCache     *model.User
	user        *user_map.Map
	verbose     bool
	pool        *pool.Pool
}

package constant

import "time"

const (
	HostEnvironment  = "HOME_ASSISTANT_HOST"
	TokenEnvironment = "HOME_ASSISTANT_TOKEN"
)

const (
	Authenticate           = "auth"
	AuthenticationRequired = "auth_required"
	AuthenticationSuccess  = "auth_ok"
	AuthenticationInvalid  = "auth_invalid"
	Event                  = "event"
	Ping                   = "ping"
	Pong                   = "pong"
	Result                 = "result"
	Subscribe              = "subscribe_events"
)

const (
	Path = "/api/websocket"
	Port = "8123"
)

const (
	ConnectOperation = "connect"
	PingInterval     = 30 * time.Second
	ReadLimit        = 16 << 20
)

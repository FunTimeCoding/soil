package assistant

import (
	"github.com/funtimecoding/soil/pkg/assistant/connection"
	"github.com/funtimecoding/soil/pkg/errors/sentry/recovery"
	"github.com/funtimecoding/soil/pkg/peer/connection_supervisor"
)

type Client struct {
	connection *connection.Connection
	supervisor *connection_supervisor.Supervisor
	recovery   *recovery.Recovery
	subscriber connection.Subscriber
}

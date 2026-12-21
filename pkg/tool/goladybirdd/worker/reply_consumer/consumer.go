package reply_consumer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/errors/sentry/recovery"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"sync"
)

type Consumer struct {
	queue    <-chan *message.Reply
	handle   func(context.Context, *message.Reply) error
	logger   *logger.Logger
	reporter face.Reporter
	recovery *recovery.Recovery
	scope    *cancel_scope.Scope
	done     chan struct{}
	start    sync.Once
}

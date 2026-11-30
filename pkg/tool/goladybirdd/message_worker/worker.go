package message_worker

import (
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/errors/sentry/recovery"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"sync"
)

type Worker struct {
	queue    <-chan *message.Reply
	handle   func(*message.Reply) error
	logger   *logger.Logger
	reporter face.Reporter
	recovery *recovery.Recovery
	stop     chan struct{}
	done     chan struct{}
	start    sync.Once
	close    sync.Once
}

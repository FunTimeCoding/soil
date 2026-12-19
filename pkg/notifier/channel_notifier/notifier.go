package channel_notifier

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
)

type Notifier struct {
	channel  string
	prefix   string
	post     Post
	logger   *logger.Logger
	reporter face.Reporter
}

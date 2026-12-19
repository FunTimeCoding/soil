package channel_notifier

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
)

func New(
	channel string,
	prefix string,
	p Post,
	l *logger.Logger,
	r face.Reporter,
) *Notifier {
	return &Notifier{
		channel:  channel,
		prefix:   prefix,
		post:     p,
		logger:   l,
		reporter: r,
	}
}

package logger

import "github.com/funtimecoding/soil/pkg/log/face"

func (l *Logger) Request(c face.Webhook) {
	c.LogWebhook(l.context, l.structured)
}

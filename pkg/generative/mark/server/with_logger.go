package server

import "github.com/funtimecoding/soil/pkg/log/logger"

func (b *Builder) WithLogger(l *logger.Logger) *Builder {
	b.logger = l

	return b
}

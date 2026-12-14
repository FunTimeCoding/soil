package module_cache

import (
	"github.com/funtimecoding/soil/pkg/go_cache/constant"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"time"
)

func New(
	directory string,
	roots []string,
	l *logger.Logger,
) *Cache {
	return &Cache{
		directory: directory,
		roots:     roots,
		logger:    l,
		age:       constant.DefaultAge,
		now:       time.Now,
	}
}

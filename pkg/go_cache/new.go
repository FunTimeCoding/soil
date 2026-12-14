package go_cache

import (
	"github.com/funtimecoding/soil/pkg/go_cache/constant"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/system/face"
	"time"
)

func New(
	directory string,
	temporary string,
	p face.ProcessClient,
	l *logger.Logger,
) *Cache {
	return &Cache{
		directory: directory,
		temporary: temporary,
		processes: p,
		logger:    l,
		age:       constant.DefaultAge,
		now:       time.Now,
	}
}

package module_cache

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"time"
)

type Cache struct {
	directory string
	roots     []string
	logger    *logger.Logger
	age       time.Duration
	now       func() time.Time
}

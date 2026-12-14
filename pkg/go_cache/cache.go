package go_cache

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/system/face"
	"time"
)

type Cache struct {
	directory string
	temporary string
	processes face.ProcessClient
	logger    *logger.Logger
	age       time.Duration
	now       func() time.Time
}

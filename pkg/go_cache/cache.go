package go_cache

import (
	"github.com/funtimecoding/soil/pkg/system/face"
	"sync/atomic"
	"time"
)

type Cache struct {
	directory string
	temporary string
	processes face.ProcessClient
	age       time.Duration
	now       func() time.Time
	trimmed   atomic.Int64
}

package module_cache

import (
	"sync/atomic"
	"time"
)

type Cache struct {
	directory string
	roots     []string
	age       time.Duration
	now       func() time.Time
	trimmed   atomic.Int64
}

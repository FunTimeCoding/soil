package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/store"
	"sync"
	"time"
)

type Service struct {
	mutex     sync.Mutex
	store     *store.Store
	logger    *logger.Logger
	predicate string
	retention time.Duration
	clock     func() time.Time
	command   func(x context.Context, s ...string) (string, error)
	stream    func(x context.Context, s ...string) face.Stream
	last      map[string]string
}

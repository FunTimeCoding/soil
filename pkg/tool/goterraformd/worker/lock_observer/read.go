package lock_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/lease"
)

type Read func(x context.Context) (*lease.Lease, error)

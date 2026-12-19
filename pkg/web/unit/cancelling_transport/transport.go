package cancelling_transport

import (
	"context"
	"sync"
)

type Transport struct {
	status int
	cancel context.CancelFunc
	mutex  sync.Mutex
	trips  int
}

package cancel_scope

import (
	"context"
	"sync"
)

type Scope struct {
	mutex   sync.Mutex
	context context.Context
	cancel  context.CancelFunc
	ended   bool
}

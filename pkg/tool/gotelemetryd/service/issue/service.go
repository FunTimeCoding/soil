package issue

import (
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/store"
	"time"
)

type Service struct {
	store *store.Store
	clock func() time.Time
}

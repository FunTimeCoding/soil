package reader

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store"
	"time"
)

type Reader struct {
	store *store.Store
	clock func() time.Time
}

package decision_queue

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store"
	"sync"
	"time"
)

type Service struct {
	mutex    sync.Mutex
	store    *store.Store
	notifier face.EventNotifier
	clock    func() time.Time
	pulse    func(x context.Context, session string, body string) error
}

package whitelist

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/store"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/types/profile_domain"
	"sync"
)

type Service struct {
	store           *store.Store
	profileDatabase string
	notifier        face.EventNotifier
	mutex           sync.Mutex
	seen            []*profile_domain.Domain
	failing         bool
}

package search

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/search_index"
	"sync/atomic"
)

type Service struct {
	store         *store.Store
	search        *search_index.Index
	harbor        string
	searchIndexed atomic.Int64
	searchTotal   atomic.Int64
}

package option

import (
	"github.com/funtimecoding/soil/pkg/lint/document_cache"
	"github.com/funtimecoding/soil/pkg/lint/pointer_cache"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/inventory"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/face"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"sync"
)

type Check struct {
	Root         string
	Fix          bool
	Index        string
	Inventory    *inventory.Inventory
	Transcript   string
	Paths        []string
	Fresh        bool
	Comment      bool
	Trees        *warm_forest.Forest
	Documents    *document_cache.Cache
	Resolved     *pointer_cache.Cache
	Snapshot     func(string) *index.Snapshot
	CommitLock   sync.Locker
	BeforeCommit func()
	SourceDaemon func() face.Client
}

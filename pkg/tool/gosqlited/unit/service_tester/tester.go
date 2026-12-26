package service_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/service/backup"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/service/catalog"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/service/query"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/sqlite_instance"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/unit/held_store"
	"testing"
	"time"
)

type Tester struct {
	Keep            time.Duration
	Reporter        *memory.Memory
	Directory       string
	BackupDirectory string
	Held            *held_store.Store
	names           []string
	moment          time.Time
	pool            *pool.Pool[sqlite_instance.Instance, *sqlite_instance.Instance, face.Connection]
	catalog         *catalog.Service
	query           *query.Service
	backup          *backup.Service
	t               *testing.T
}

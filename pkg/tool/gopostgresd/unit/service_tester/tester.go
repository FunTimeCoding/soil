package service_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/inventory/pool"
	"github.com/funtimecoding/soil/pkg/postgres/face"
	"github.com/funtimecoding/soil/pkg/postgres/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/external/dump_program/mock_dump"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/service/backup"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/service/catalog"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/service/query"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
	"testing"
	"time"
)

type Tester struct {
	Keep      time.Duration
	instances map[string]*mock_client.Client
	Reporter  *memory.Memory
	Dump      *mock_dump.Program
	Directory string
	pool      *pool.Pool[postgres_instance.Instance, *postgres_instance.Instance, *instance_client.Client[face.PostgresClient]]
	catalog   *catalog.Service
	query     *query.Service
	backup    *backup.Service
	t         *testing.T
}

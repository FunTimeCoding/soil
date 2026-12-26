package option

import (
	"github.com/funtimecoding/soil/pkg/postgres/face"
	gopostgresd "github.com/funtimecoding/soil/pkg/tool/gopostgresd/face"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
	"github.com/funtimecoding/soil/pkg/web/option"
	"time"
)

type Postgres struct {
	option.Web
	Metric          option.Web
	Inventory       *postgres_instance.Inventory
	Client          func(*postgres_instance.Instance) (face.PostgresClient, error)
	BackupDirectory string
	BackupKeep      time.Duration
	Dump            gopostgresd.Dump
	Clock           func() time.Time
}

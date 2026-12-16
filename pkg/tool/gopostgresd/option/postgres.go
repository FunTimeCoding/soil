package option

import (
	"github.com/funtimecoding/soil/pkg/postgres/face"
	gopostgresd "github.com/funtimecoding/soil/pkg/tool/gopostgresd/face"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/inventory/instance"
	"github.com/funtimecoding/soil/pkg/web/option"
	"time"
)

type Postgres struct {
	option.Web
	Metric          option.Web
	Inventory       *instance.Inventory
	Client          func(*instance.Instance) (face.PostgresClient, error)
	BackupDirectory string
	BackupKeep      time.Duration
	Dump            gopostgresd.Dump
	Clock           func() time.Time
}

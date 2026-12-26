package option

import (
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/types/sqlite_instance"
	"github.com/funtimecoding/soil/pkg/web/option"
	"time"
)

type Lite struct {
	option.Web
	Metric          option.Web
	Inventory       *sqlite_instance.Inventory
	Connect         func(*sqlite_instance.Instance) (face.Connection, error)
	BackupDirectory string
	BackupKeep      time.Duration
	Holders         face.Holders
	Clock           func() time.Time
}

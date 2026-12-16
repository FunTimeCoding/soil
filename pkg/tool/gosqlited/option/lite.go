package option

import (
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/face"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/inventory/instance"
	"github.com/funtimecoding/soil/pkg/web/option"
	"time"
)

type Lite struct {
	option.Web
	Inventory       *instance.Inventory
	Connect         func(*instance.Instance) (face.Connection, error)
	BackupDirectory string
	BackupKeep      time.Duration
	Holders         face.Holders
	Clock           func() time.Time
}

package option

import (
	"github.com/funtimecoding/soil/pkg/backrest"
	"github.com/funtimecoding/soil/pkg/backrest/face"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/system/linux/systemd/show"
	"github.com/funtimecoding/soil/pkg/tool/gobackrestd/constant"
)

func New() *Exporter {
	return &Exporter{
		Source: func() face.BackrestClient {
			return backrest.NewEnvironment()
		},
		Unit: environment.Slice(constant.UnitEnvironment),
		Show: show.Local,
	}
}

package option

import (
	"github.com/funtimecoding/soil/pkg/nut"
	"github.com/funtimecoding/soil/pkg/nut/face"
	"github.com/funtimecoding/soil/pkg/tool/gobatteryd/types/nut_instance"
)

func New() *Exporter {
	return &Exporter{
		Source: func(i *nut_instance.Instance) face.Client {
			return nut.New(i.Host, i.ServerPort())
		},
	}
}

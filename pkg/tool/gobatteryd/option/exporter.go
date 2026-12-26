package option

import (
	"github.com/funtimecoding/soil/pkg/nut/face"
	"github.com/funtimecoding/soil/pkg/tool/gobatteryd/types/nut_instance"
	"github.com/funtimecoding/soil/pkg/web/option"
)

type Exporter struct {
	Metric    option.Web
	Inventory *nut_instance.Inventory
	Verbose   bool
	Source    func(i *nut_instance.Instance) face.Client
}

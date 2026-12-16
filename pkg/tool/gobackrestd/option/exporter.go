package option

import (
	"context"
	"github.com/funtimecoding/soil/pkg/backrest/face"
	"github.com/funtimecoding/soil/pkg/system/linux/systemd/show"
	"github.com/funtimecoding/soil/pkg/web/option"
)

type Exporter struct {
	Metric  option.Web
	Verbose bool
	Source  func() face.BackrestClient
	Unit    []string
	Show    func(context.Context, string) (*show.Result, error)
}

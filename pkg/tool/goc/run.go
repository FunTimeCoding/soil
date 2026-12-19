package goc

import (
	"context"
	"github.com/funtimecoding/soil/pkg/ceph/goc"
	"github.com/funtimecoding/soil/pkg/tool/goc/option"
)

func Run(x context.Context, o *option.Ceph) {
	goc.Run(x, o.Directory, o.Command, false)
}

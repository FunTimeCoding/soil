package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	gomemorydConstant "github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/option"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/server"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/check"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/commit"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/diff"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/file"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/module"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/packages"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/pattern"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/reference"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/symbol"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/usage"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace"
)

func New(
	o *option.Source,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	m := o.Memory()
	g := peer.New(gomemorydConstant.Identity.Name(), m.Address(), m, l, r)
	w := workspace.New(o.IndexDirectory)
	c := commit.New(o.Inventory, w, m, g, r)
	u := module.New(o.Inventory, c)
	y := symbol.New(w, c)
	f := reference.New(o.Inventory, w, c)
	result := &Daemon{
		memory:    m,
		guard:     g,
		usage:     usage.New(w),
		check:     check.New(o.Inventory, c, w, o.IndexDirectory, r),
		diff:      diff.New(o.Inventory, u),
		module:    u,
		workspace: w,
		modelContext: model_context.New(
			file.New(c),
			u,
			packages.New(w, c),
			pattern.New(w, c),
			f,
			y,
			r,
			t,
			l,
		),
	}
	result.server = server.New(
		result.usage,
		f,
		result.check,
		result.diff,
		result.module,
		result.workspace,
		y,
		r,
		t,
	)

	return result
}

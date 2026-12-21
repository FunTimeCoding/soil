package top_stats_program

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/run"
)

func (p *Program) python(x context.Context, arguments ...string) error {
	r := run.New().NoPanic()
	r.Directory = p.path
	r.Start(x, append([]string{"python"}, arguments...)...)

	return r.Error
}

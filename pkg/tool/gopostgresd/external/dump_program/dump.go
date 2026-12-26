package dump_program

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
	"slices"
)

func (p *Program) Dump(
	x context.Context,
	i *postgres_instance.Instance,
	path string,
) error {
	_, e := p.run(
		x,
		i,
		constant.Identity.Name(),
		slices.Concat(
			[]string{constant.DumpProgram, "--format=custom", "--file", path},
			connectArguments(i, i.Database),
		)...,
	)

	return e
}

package dump_program

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/run"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
	"slices"
)

func (p *Program) run(
	x context.Context,
	i *postgres_instance.Instance,
	application string,
	a ...string,
) (string, error) {
	r := run.New().NoPanic()

	if i != nil {
		r.Environment(constant.PasswordEnvironment, i.Password)
	}

	r.Environment(constant.ApplicationNameEnvironment, application)
	result := r.Start(x, slices.Concat(p.program, a)...)

	if r.Error != nil && i != nil {
		return result, failure(i, r.Error)
	}

	return result, r.Error
}

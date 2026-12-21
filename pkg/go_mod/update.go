package go_mod

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system/run"
)

func Update(
	x context.Context,
	directory string,
	name string,
	skipProxy bool,
	tolerateError bool,
) {
	console.Format("%s\n", name)
	r := run.New()
	r.Panic = false
	r.Directory = directory

	if skipProxy {
		r.Environment(soil.Proxy, soil.Direct)
	}

	r.Start(x, soil.Go, soil.Get, name)

	if r.Error != nil && IsDeadTag(r.ErrorString) {
		if recovered := recoverDeadTag(
			x,
			directory,
			name,
			r.ErrorString,
			skipProxy,
		); recovered != nil {
			r = recovered
		}
	}

	r.Print()

	if !tolerateError {
		errors.Panic(r.Error)
	}
}

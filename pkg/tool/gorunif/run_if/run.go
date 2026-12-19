package run_if

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/git/changed"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/run"
	"github.com/funtimecoding/soil/pkg/tool/gorunif/run_if/option"
)

func Run(x context.Context, o *option.RunIf) bool {
	var r *changed.Range

	if o.Base == "" {
		r = changed.NewPush(x, o.Directory)
	} else {
		r = changed.New(o.Base, o.Head)
	}

	if !r.All && !Matches(o, r.Files(x, o.Directory)) {
		return false
	}

	e := run.New()
	e.Directory = o.Directory
	e.Execute(x, systemConstant.Shell, systemConstant.ShellCommand, o.Execute)

	if o.Verbose {
		console.Format("Ran: %s\n", o.Execute)
	}

	return true
}

package gocheck

import (
	"github.com/funtimecoding/soil/pkg/errors/load_failure"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/constant"
)

func exitOnFailure(
	t *terminal.Terminal,
	e error,
) {
	if e == nil {
		return
	}

	if f, okay := load_failure.As(e); okay {
		t.Exitf(constant.LoadFailureText, f.Package, f.Cause)
	}

	t.Exitf("%s\n", e)
}

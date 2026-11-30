package main

import (
	"github.com/funtimecoding/soil/pkg/errors/load_failure"
	"github.com/funtimecoding/soil/pkg/terminal"
)

func exitOnFailure(
	t *terminal.Terminal,
	e error,
) {
	if e == nil {
		return
	}

	if f, okay := load_failure.As(e); okay {
		t.Exitf("does not load: %s - %v\n", f.Package, f.Cause)
	}

	t.Exitf("%s\n", e)
}

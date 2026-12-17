package gocheck

import (
	"context"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/inventory"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/option"
)

func runRoot(
	x context.Context,
	t *terminal.Terminal,
	v *option.Invocation,
	o *option.Check,
	arguments []string,
) {
	o.Root, o.Paths = repository(t, v, arguments)
	o.Index = index.DefaultDirectory(v.Home)
	o.Inventory = inventory.LoadOptional(inventory.DefaultPath(v.Home))

	if v.Reach != "" {
		transcript, e := Transcript(x, v.Reach, v.Session, v.Home)

		if e != nil {
			t.Exitf("%s\n", e)
		}

		o.Transcript = transcript
	}

	if !v.Local {
		o.SourceDaemon = v.SourceDaemon
	}

	result, e := Check(x, o)

	if e != nil {
		t.Exitf("%s\n", e)
	}

	if found := Print(result, v.Summary); found {
		t.Exit(1)
	}
}

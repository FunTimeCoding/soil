package gocheck

import (
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/terminal"
	"github.com/funtimecoding/soil/pkg/tool/gocheck/option"
)

func repository(
	t *terminal.Terminal,
	v *option.Invocation,
	arguments []string,
) (string, []string) {
	root, work, e := lint.Root(v.Root, v.WorkDirectory)

	if e != nil {
		t.Exitf("%s\n", e)
	}

	paths, f := lint.Scopes(root, work, arguments)

	if f != nil {
		t.Exitf("%s\n", f)
	}

	return root, paths
}

package lint

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lint/option"
	"github.com/funtimecoding/soil/pkg/lint/output"
)

func Lint(
	x context.Context,
	name string,
	root string,
	o *option.Lint,
) bool {
	r := Report(x, name, root, o)
	hasBlocked := output.Print(r, o.Summary)

	if o.Unchecked {
		output.PrintUnchecked(r.Unchecked)
	}

	return hasBlocked
}

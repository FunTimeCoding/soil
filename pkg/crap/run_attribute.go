package crap

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/crap/constant"
	"github.com/funtimecoding/soil/pkg/crap/coverage"
	"github.com/funtimecoding/soil/pkg/crap/index"
	"github.com/funtimecoding/soil/pkg/crap/option"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"slices"
)

func RunAttribute(x context.Context, o *option.Attribute) int {
	if slices.Contains(o.Patterns, constant.AllPackages) {
		console.Format(constant.AttributeUnscoped)

		return 1
	}

	if v := index.ParallelTests(o.Root, o.Patterns...); len(v) > 0 {
		console.Format(constant.ParallelRefused, join.NewLine(v))

		return 1
	}

	i, okay := loadedIndex(o.Root, o.Patterns)

	if !okay {
		return 1
	}

	m := Attribute(
		x,
		o.Root,
		i,
		coverage.TestPackages(x, o.Root, o.Patterns...),
		o.Patterns,
	)

	if o.Notation {
		console.Line(notation.MarshalIndent(m))

		return 0
	}

	printMatrix(m, i, o)

	return 0
}

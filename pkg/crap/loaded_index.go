package crap

import (
	"github.com/funtimecoding/soil/pkg/crap/index"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/load_failure"
	"github.com/funtimecoding/soil/pkg/system/writer"
	"os"
)

func loadedIndex(
	root string,
	patterns []string,
) (*index.Index, bool) {
	i, e := index.Load(root, patterns...)

	if f, okay := load_failure.As(e); okay {
		writer.Print(os.Stderr, "does not load: %s - %v\n", f.Package, f.Cause)

		return nil, false
	}

	errors.PanicOnError(e)

	return i, true
}

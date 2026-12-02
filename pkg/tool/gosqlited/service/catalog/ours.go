package catalog

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/caller_left"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/errors/validation"
)

func ours(
	x context.Context,
	e error,
) error {
	if x.Err() != nil {
		return caller_left.New(e)
	}

	if validation.Is(e) {
		return unexpected.Format("catalogue query refused: %s", e)
	}

	return e
}

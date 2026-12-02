package query

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/caller_left"
)

func theirs(
	x context.Context,
	e error,
) error {
	if x.Err() != nil {
		return caller_left.New(e)
	}

	return e
}

package document_projection

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/suspended"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
)

func ended(
	x context.Context,
	e error,
) bool {
	return unavailable.Is(e) || suspended.Is(e) || x.Err() != nil
}

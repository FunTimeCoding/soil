package discord

import (
	"errors"
	"github.com/disgoorg/disgo/rest"
	"github.com/funtimecoding/soil/pkg/errors/connection"
	"github.com/funtimecoding/soil/pkg/web/detail_error"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func wrapError(e error) error {
	if e == nil {
		return nil
	}

	f, okay := errors.AsType[*rest.Error](e)

	if !okay || f.Response == nil {
		if g := connection.Classify(e); g != nil {
			return g
		}

		return e
	}

	if g := refusal.Status(f.Response.StatusCode, f.Error()); g != nil {
		return g
	}

	return detail_error.New(f.Error(), f.Response.Status).WithBody(f.RsBody)
}

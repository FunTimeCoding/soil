package alert

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/silence_request"
)

func (s *Service) SetSilence(
	x context.Context,
	instance string,
	r *silence_request.Request,
) (string, error) {
	if r.Alert == "" {
		return "", validation.New("alert is required")
	}

	d, e := r.Span()

	if e != nil {
		return "", e
	}

	narrow, f := r.Narrow()

	if f != nil {
		return "", f
	}

	return s.CreateSilence(x, instance, r.Alert, narrow, r.Comment, d)
}

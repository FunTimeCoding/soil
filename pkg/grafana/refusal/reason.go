package refusal

import (
	"errors"
	"net/http"
)

func reason(
	e error,
	code int,
) string {
	c, okay := errors.AsType[carrying](e)

	if !okay || c.GetPayload() == nil || c.GetPayload().Message == nil {
		return http.StatusText(code)
	}

	return *c.GetPayload().Message
}

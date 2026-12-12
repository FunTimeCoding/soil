package refusal

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/errors/connection"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
)

func Classify(e error) error {
	if e == nil {
		return nil
	}

	if f := connection.Classify(e); f != nil {
		return f
	}

	var g *netbox.GenericOpenAPIError

	if !errors.As(e, &g) {
		return e
	}

	code := status(g.Error())

	if code == 0 {
		return New(code, g.Error())
	}

	return New(code, reason(g.Body(), g.Error()))
}

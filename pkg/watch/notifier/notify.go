package notifier

import (
	"context"
	goclaudedConstant "github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (n *Notifier) Notify(
	x context.Context,
	callsign string,
	body string,
	d goclaudedConstant.Delivery,
) error {
	if callsign == "" {
		return nil
	}

	return n.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return n.connector.Notify(y, callsign, n.source, body, d)
		},
	)
}

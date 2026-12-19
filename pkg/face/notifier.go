package face

import "context"

type Notifier interface {
	Notify(
		x context.Context,
		f string,
		a ...any,
	)
}

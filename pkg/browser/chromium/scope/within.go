package scope

import "context"

func Within(
	x context.Context,
	parent context.Context,
) (context.Context, context.CancelFunc) {
	result, cancel := context.WithCancel(parent)

	if x.Err() != nil {
		cancel()

		return result, cancel
	}

	stop := context.AfterFunc(x, cancel)

	return result, func() {
		stop()
		cancel()
	}
}

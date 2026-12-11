package face

import "context"

type ChromiumPageBehaviour interface {
	Evaluate(
		x context.Context,
		expression string,
		out any,
	) error
	EvaluatePromise(
		x context.Context,
		expression string,
		out any,
	) error
	Reload(x context.Context) error
	ResumePage(x context.Context) error
}

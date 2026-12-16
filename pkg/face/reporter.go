package face

import "context"

type Reporter interface {
	Capture(
		x context.Context,
		e error,
	) string
	CaptureException(e error) string
	CaptureDetail(
		e error,
		key string,
		detail map[string]any,
	) string
	Recover(v any) string
}

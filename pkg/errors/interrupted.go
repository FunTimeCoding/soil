package errors

func Interrupted(v any) bool {
	e, okay := v.(error)

	return okay && Canceled(e)
}

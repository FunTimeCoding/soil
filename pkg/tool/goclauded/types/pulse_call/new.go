package pulse_call

func New(
	session string,
	body string,
	immediate bool,
) *Call {
	return &Call{Session: session, Body: body, Immediate: immediate}
}

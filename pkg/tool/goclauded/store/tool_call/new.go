package tool_call

import "time"

func New(
	session string,
	call string,
	tool string,
	input string,
	failed bool,
	callTime time.Time,
) *Call {
	return &Call{
		SessionIdentifier: session,
		CallIdentifier:    call,
		Tool:              tool,
		Input:             input,
		Failed:            failed,
		CallTime:          callTime,
	}
}

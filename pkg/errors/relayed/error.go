package relayed

func (e *RelayedError) Error() string { return e.cause.Error() }

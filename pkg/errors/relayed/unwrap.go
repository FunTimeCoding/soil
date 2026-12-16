package relayed

func (e *RelayedError) Unwrap() error { return e.cause }

package suspended

func (e *Suspended) Unwrap() error { return e.cause }

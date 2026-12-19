package absent

func (e *Absent) Unwrap() error { return e.cause }

package entry

func (e *Entry) Reset() *Entry {
	e.reset = true

	return e
}

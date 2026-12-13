package entry

func (e *Entry) Preserve() *Entry {
	e.preserve = true

	return e
}

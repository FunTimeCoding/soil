package event

func (e Event) Cursor() uint {
	return e.Identifier
}

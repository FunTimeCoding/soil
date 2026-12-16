package record

func (r Record) Cursor() uint {
	return r.Identifier
}

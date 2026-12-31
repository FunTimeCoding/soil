package closing_reader

func (r *Reader) Read(b []byte) (int, error) {
	r.hook()

	return r.text.Read(b)
}

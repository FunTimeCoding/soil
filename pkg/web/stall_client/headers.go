package stall_client

func (b *Builder) Headers(h map[string]string) *Builder {
	b.headers = h

	return b
}

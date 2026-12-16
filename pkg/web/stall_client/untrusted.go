package stall_client

func (b *Builder) Untrusted() *Builder {
	b.untrusted = true

	return b
}

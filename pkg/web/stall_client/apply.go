package stall_client

func (b *Builder) Apply(o ...Option) *Builder {
	for _, f := range o {
		f(b)
	}

	return b
}

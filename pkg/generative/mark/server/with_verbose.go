package server

func (b *Builder) WithVerbose() *Builder {
	b.verbose = true

	return b
}

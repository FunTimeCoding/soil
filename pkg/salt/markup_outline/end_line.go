package markup_outline

func (b *Builder) endLine() {
	if b.current == nil {
		return
	}

	if b.current.Placed {
		b.lines = append(b.lines, b.current)
	}

	b.current = nil
}

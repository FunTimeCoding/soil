package remediation_builder

func (b *Builder) Omit(vulnerability string) {
	b.unimportant[vulnerability] = true
}

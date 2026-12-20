package addition

func (p *Parameter) WithAlternatives(expressions ...string) *Parameter {
	p.Alternatives = expressions

	return p
}

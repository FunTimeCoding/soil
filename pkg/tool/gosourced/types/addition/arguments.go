package addition

func (p *Parameter) Arguments() []string {
	return append([]string{p.Argument}, p.Alternatives...)
}

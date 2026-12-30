package mock_parser

func (p *Parser) Fail(
	method any,
	e error,
) {
	p.failures.Set(method, e)
}

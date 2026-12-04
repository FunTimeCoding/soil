package jinja_parser

import "github.com/funtimecoding/soil/pkg/errors/validation"

func (p *Parser) recovered(e *error) {
	r := recover()

	if r == nil {
		return
	}

	if d, invalid := r.(*validation.Detail); invalid {
		*e = d

		return
	}

	panic(r)
}

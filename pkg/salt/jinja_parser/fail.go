package jinja_parser

import "github.com/funtimecoding/soil/pkg/errors/validation"

func (p *Parser) fail(message string) {
	t := p.current()

	if t == nil {
		panic(validation.New("end of template: %s", message))
	}

	panic(
		validation.New(
			"line %d column %d: %s, got %q",
			t.Line,
			t.Column,
			message,
			t.Text,
		),
	)
}

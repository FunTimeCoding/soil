package jinja_tester

import "github.com/funtimecoding/soil/pkg/salt/jinja_parser"

func (s *Tester) ParseFailure(name string) string {
	s.t.Helper()
	_, e := jinja_parser.New(s.Tokens(name)).Parse()

	if e == nil {
		s.t.Fatalf("%s parsed without failure", name)
	}

	return e.Error()
}

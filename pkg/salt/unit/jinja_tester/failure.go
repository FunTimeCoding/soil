package jinja_tester

import (
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	"github.com/funtimecoding/soil/pkg/salt/jinja_lexer"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
)

func (s *Tester) Failure(name string) string {
	s.t.Helper()
	_, e := jinja_lexer.New(
		fixture.Read(systemConstant.SaltPath, "jinja", name),
	).Tokens()

	if e == nil {
		s.t.Fatalf("%s lexed without failure", name)
	}

	return e.Error()
}

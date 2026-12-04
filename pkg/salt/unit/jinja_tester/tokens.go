package jinja_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	"github.com/funtimecoding/soil/pkg/salt/jinja_lexer"
	"github.com/funtimecoding/soil/pkg/salt/types/token"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
)

func (s *Tester) Tokens(name string) []*token.Token {
	s.t.Helper()
	result, e := jinja_lexer.New(
		fixture.Read(systemConstant.SaltPath, "jinja", name),
	).Tokens()
	assert.FatalOnError(s.t, e)

	return result
}

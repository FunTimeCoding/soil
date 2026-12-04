package jinja_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/salt/jinja_parser"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

func (s *Tester) Template(name string) *node.Node {
	s.t.Helper()
	result, e := jinja_parser.New(s.Tokens(name)).Parse()
	assert.FatalOnError(s.t, e)

	return result
}

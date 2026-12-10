package policy

import (
	"github.com/funtimecoding/soil/pkg/generative/anthropic/claude/permission/allowlist"
	"mvdan.cc/sh/v3/syntax"
)

type Walk struct {
	rules         []*allowlist.Rule
	roots         []string
	prefixes      []string
	repositories  []string
	configuration []string
	origin        string
	base          string
	variables     map[string]string
	functions     map[string]*syntax.Stmt
	calling       []string
	commands      int
	classes       []string
	sources       []string
	blockers      []string
}

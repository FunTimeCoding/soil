package node

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
)

type Node struct {
	Kind           constant.NodeKind
	Text           string
	Name           string
	Converter      string
	Expression     *expression.Expression
	Target         *expression.Expression
	Condition      *expression.Expression
	Arguments      []*expression.Expression
	Defaults       []*expression.Expression
	Names          []string
	Aliases        []string
	Context        bool
	IgnoreMissing  bool
	Body           []*Node
	Alternatives   []*Node
	Otherwise      []*Node
	Line           int
	Column         int
}

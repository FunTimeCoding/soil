package jinja_tester

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
)

func (s *Tester) Outputs(name string) []string {
	s.t.Helper()
	result := []string{}
	var walk func([]*node.Node)
	walk = func(nodes []*node.Node) {
		for _, n := range nodes {
			if n.Kind == constant.NodeKindPrint {
				result = append(result, shape(n.Expression))
			}

			walk(n.Body)
			walk(n.Alternatives)
			walk(n.Otherwise)
		}
	}
	walk(s.Template(name).Body)

	return result
}

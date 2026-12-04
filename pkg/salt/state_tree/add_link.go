package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/edge"
	"github.com/funtimecoding/soil/pkg/salt/types/link"
	"strings"
)

func (t *Tree) addLink(
	owner string,
	e *edge.Edge,
	target string,
) {
	if strings.Contains(target, constant.VariableBegin) {
		t.links[owner] = append(
			t.links[owner],
			link.New(e, "", dynamicPattern(target)),
		)

		return
	}

	t.links[owner] = append(t.links[owner], link.New(e, target, nil))
}

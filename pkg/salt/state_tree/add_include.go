package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"strings"
)

func (t *Tree) addInclude(
	owner string,
	target string,
) {
	if strings.Contains(target, constant.VariableBegin) {
		t.statePattern[owner] = append(
			t.statePattern[owner],
			dynamicPattern(target),
		)

		return
	}

	t.includes[owner] = append(t.includes[owner], target)
}

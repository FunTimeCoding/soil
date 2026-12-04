package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/top_entry"
)

func (t *Tree) rendered(e *top_entry.Entry) bool {
	for _, m := range t.minions {
		if t.entryTruth(e, m) != constant.TruthFalse {
			return true
		}
	}

	return false
}

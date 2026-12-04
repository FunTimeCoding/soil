package state_tree

import "github.com/funtimecoding/soil/pkg/salt/types/parse_failure"

func (t *Tree) Blocking() []*parse_failure.Failure {
	reached, possible, _ := t.walk(t.entriesWhere(isLive))

	return t.blockingFailures(stateUnion(reached, possible))
}

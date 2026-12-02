package gosalt

import "github.com/funtimecoding/soil/pkg/salt/state_tree"

func citedTree(
	work string,
	directories []string,
	pillar []string,
	environments []string,
) *state_tree.Tree {
	result := state_tree.New(resolved(work, directories), environments)
	result.Cite(state_tree.New(resolved(work, pillar), environments).Served())

	return result
}

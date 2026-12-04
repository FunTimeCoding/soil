package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/parse_failure"
	"strings"
)

func (t *Tree) blockingFailures(live map[string]bool) []*parse_failure.Failure {
	top := strings.TrimSuffix(constant.TopFile, constant.StateExtension)
	result := []*parse_failure.Failure{}

	for _, f := range t.unparsedStates() {
		if live[f.State] || f.State == top {
			result = append(result, f)
		}
	}

	return append(result, t.citedFailures...)
}

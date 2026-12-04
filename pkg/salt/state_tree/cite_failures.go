package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/parse_failure"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func (t *Tree) CiteFailures(failures []*parse_failure.Failure) {
	for _, f := range failures {
		t.citedFailures = append(
			t.citedFailures,
			parse_failure.New(
				join.Empty(constant.PillarFailurePrefix, f.State),
				f.Error,
			),
		)
	}
}

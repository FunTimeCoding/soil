package gosalt

import (
	"github.com/funtimecoding/soil/pkg/salt/types/incomplete_analysis"
	"github.com/funtimecoding/soil/pkg/salt/types/parse_failure"
	"github.com/funtimecoding/soil/pkg/terminal"
)

func analysisRefusal(
	t *terminal.Terminal,
	tree string,
	failures []*parse_failure.Failure,
) bool {
	if len(failures) == 0 {
		return false
	}

	e := incomplete_analysis.New(failures)
	e.Tree = tree
	t.EmitValue(nil, e)

	return true
}

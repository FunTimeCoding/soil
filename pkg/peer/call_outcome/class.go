package call_outcome

import (
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/peer/constant"
)

func Class(e error) string {
	if e == nil {
		return constant.OkayOutcome
	}

	if c := classify.Class(e); c != "" {
		return c
	}

	return constant.UnclassifiedOutcome
}

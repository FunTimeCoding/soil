package label_holder

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/face"
)

func adopt(
	x context.Context,
	l face.Labeller,
	sessionIdentifier string,
	r *Rule,
	from string,
) (bool, error) {
	if len(r.Compatible) == 0 {
		return l.ClaimLabel(x, sessionIdentifier, r.Key, r.Value, from)
	}

	if e := l.AddLabel(x, sessionIdentifier, r.Key, r.Value, from); e != nil {
		return false, e
	}

	return true, nil
}

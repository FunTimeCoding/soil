package label_holder

import (
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/face"
)

func Apply(
	x context.Context,
	l face.Labeller,
	p *Plan,
	r *Rule,
	from string,
) (string, error) {
	var failures []error

	for _, u := range p.Unset {
		if _, e := l.ReleaseLabel(
			x,
			u.Identifier,
			r.Key,
			u.Value,
			from,
		); e != nil {
			failures = append(failures, e)
		}
	}

	if p.Adopt == "" {
		return p.Holder, errors.Join(failures...)
	}

	claimed, e := adopt(x, l, p.Adopt, r, from)

	if e != nil {
		failures = append(failures, e)
	}

	if !claimed {
		return "", errors.Join(failures...)
	}

	return p.Holder, errors.Join(failures...)
}

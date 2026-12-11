package silence_request

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/prometheus/alertmanager/matcher/parse"
	"github.com/prometheus/alertmanager/pkg/labels"
)

func (r *Request) Narrow() (labels.Matchers, error) {
	if r.Matchers == "" {
		return nil, nil
	}

	result, e := parse.Matchers(r.Matchers)

	if e != nil {
		return nil, validation.New("invalid matchers: %s", e)
	}

	return result, nil
}

package silence_request

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"time"
)

func (r *Request) Span() (time.Duration, error) {
	if r.Duration == "" {
		return 0, nil
	}

	result, e := time.ParseDuration(r.Duration)

	if e != nil {
		return 0, validation.New("invalid duration: %s", e)
	}

	return result, nil
}

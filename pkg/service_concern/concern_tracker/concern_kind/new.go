package concern_kind

import (
	"github.com/funtimecoding/soil/pkg/service_concern/concern"
	"github.com/funtimecoding/soil/pkg/service_concern/constant"
	"time"
)

func New(
	name string,
	minimumAge time.Duration,
	sources []string,
) *Kind {
	result := &Kind{
		Name:       name,
		MinimumAge: minimumAge,
		Sources:    sources,
		Loaded:     map[string]bool{},
		Concerns:   map[string][]*concern.Concern{},
		Reasons:    map[string]string{},
	}

	for _, s := range sources {
		result.Reasons[s] = constant.UnreadReason
	}

	return result
}

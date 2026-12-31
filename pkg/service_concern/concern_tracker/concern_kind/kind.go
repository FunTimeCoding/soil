package concern_kind

import (
	"github.com/funtimecoding/soil/pkg/service_concern/concern"
	"time"
)

type Kind struct {
	Name       string
	MinimumAge time.Duration
	Sources    []string
	Loaded     map[string]bool
	Concerns   map[string][]*concern.Concern
	Reasons    map[string]string
}

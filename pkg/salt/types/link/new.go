package link

import (
	"github.com/funtimecoding/soil/pkg/salt/types/edge"
	"regexp"
)

func New(
	e *edge.Edge,
	target string,
	pattern *regexp.Regexp,
) *Link {
	return &Link{Edge: e, Target: target, Pattern: pattern}
}

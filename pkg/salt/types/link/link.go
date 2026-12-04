package link

import (
	"github.com/funtimecoding/soil/pkg/salt/types/edge"
	"regexp"
)

type Link struct {
	Edge    *edge.Edge
	Target  string
	Pattern *regexp.Regexp
}

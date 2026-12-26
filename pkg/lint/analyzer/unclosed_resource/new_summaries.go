package unclosed_resource

import (
	"github.com/funtimecoding/soil/pkg/lint/fact"
	"golang.org/x/tools/go/packages"
)

func NewSummaries(
	loaded []*packages.Package,
	o ...Option,
) *Summaries {
	c := &collection{
		loaded:    make(map[string]bool, len(loaded)),
		summaries: make([]*fact.Summary, 0, len(loaded)),
	}

	for _, p := range loaded {
		c.loaded[p.PkgPath] = true
		c.summaries = append(c.summaries, Extract(p))
	}

	for _, v := range o {
		v(c)
	}

	return merge(c.summaries)
}

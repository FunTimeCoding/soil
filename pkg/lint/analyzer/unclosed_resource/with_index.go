package unclosed_resource

import (
	"github.com/funtimecoding/soil/pkg/lint/fact"
	"github.com/funtimecoding/soil/pkg/source/index"
)

func WithIndex(snapshot *index.Snapshot) Option {
	return func(c *collection) {
		c.summaries = append(
			c.summaries,
			index.Externals[*fact.Summary](snapshot, Kind())...,
		)
	}
}

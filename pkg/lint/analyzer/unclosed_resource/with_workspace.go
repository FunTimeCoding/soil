package unclosed_resource

import (
	"github.com/funtimecoding/soil/pkg/lint/fact"
	"github.com/funtimecoding/soil/pkg/source/index"
)

func WithWorkspace(snapshot *index.Snapshot) Option {
	return func(c *collection) {
		for path, s := range index.Facts[*fact.Summary](snapshot, Kind()) {
			if !c.loaded[path] {
				c.summaries = append(c.summaries, s)
			}
		}

		WithIndex(snapshot)(c)
	}
}

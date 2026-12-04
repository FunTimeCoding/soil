package top_reader

import (
	"github.com/funtimecoding/soil/pkg/salt/markup_outline"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
	"github.com/funtimecoding/soil/pkg/salt/types/top_entry"
)

func (r *Reader) Read(template *node.Node) ([]*top_entry.Entry, error) {
	for _, e := range markup_outline.New().Build(template).Entries {
		key, value, isKey := markup_outline.MappingKey(e.Content)

		if !isKey || value != "" {
			return nil, entryFailure(e)
		}

		for _, target := range e.Children {
			if f := r.target(markup_outline.Unquote(key), target); f != nil {
				return nil, f
			}
		}
	}

	return r.entries, nil
}

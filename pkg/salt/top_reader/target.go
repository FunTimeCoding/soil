package top_reader

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/markup_outline"
	"github.com/funtimecoding/soil/pkg/salt/types/outline_entry"
)

func (r *Reader) target(
	environment string,
	e *outline_entry.Entry,
) error {
	key, value, isKey := markup_outline.MappingKey(e.Content)
	_, isItem := markup_outline.ListValue(e.Content)

	if isItem || !isKey {
		return entryFailure(e)
	}

	target := markup_outline.Unquote(key)

	if value == "" {
		return r.block(environment, target, e.Children)
	}

	single := guardedEntry(environment, target, value, e.Guards)
	single.Match = constant.MatchCompound
	r.entries = append(r.entries, single)

	return nil
}

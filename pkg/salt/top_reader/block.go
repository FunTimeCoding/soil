package top_reader

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/markup_outline"
	"github.com/funtimecoding/soil/pkg/salt/types/outline_entry"
	"github.com/funtimecoding/soil/pkg/salt/types/top_entry"
)

func (r *Reader) block(
	environment string,
	target string,
	items []*outline_entry.Entry,
) error {
	match := constant.MatchCompound
	var result []*top_entry.Entry

	for _, item := range items {
		content, listed := markup_outline.ListValue(item.Content)

		if !listed || content == "" {
			return entryFailure(item)
		}

		key, value, isKey := markup_outline.MappingKey(content)

		switch {
		case !isKey:
			result = append(
				result,
				guardedEntry(environment, target, content, item.Guards),
			)
		case value == "":
			return entryFailure(item)
		case key == constant.MatchKey:
			match = markup_outline.Unquote(value)
		default:
			result = append(
				result,
				guardedEntry(
					markup_outline.Unquote(key),
					target,
					value,
					item.Guards,
				),
			)
		}
	}

	for _, entry := range result {
		entry.Match = match
	}

	r.entries = append(r.entries, result...)

	return nil
}

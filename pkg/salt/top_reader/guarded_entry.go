package top_reader

import (
	"github.com/funtimecoding/soil/pkg/salt/markup_outline"
	"github.com/funtimecoding/soil/pkg/salt/types/guard"
	"github.com/funtimecoding/soil/pkg/salt/types/top_entry"
)

func guardedEntry(
	environment string,
	target string,
	state string,
	guards []*guard.Guard,
) *top_entry.Entry {
	result := top_entry.New(
		environment,
		target,
		markup_outline.Unquote(state),
		false,
	)

	if len(guards) > 0 {
		result.Guards = guards
	}

	return result
}

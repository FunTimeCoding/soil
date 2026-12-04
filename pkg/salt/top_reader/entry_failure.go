package top_reader

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/salt/types/outline_entry"
)

func entryFailure(e *outline_entry.Entry) error {
	return validation.New(
		"line %d column %d: top entry not supported, got %q",
		e.Line,
		e.Indent+1,
		e.Content,
	)
}

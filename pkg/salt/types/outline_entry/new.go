package outline_entry

import "github.com/funtimecoding/soil/pkg/salt/types/guard"

func New(
	content string,
	indent int,
	line int,
	guards []*guard.Guard,
) *Entry {
	return &Entry{
		Content: content,
		Indent:  indent,
		Line:    line,
		Guards:  guards,
	}
}

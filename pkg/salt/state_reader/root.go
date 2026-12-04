package state_reader

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/markup_outline"
	"github.com/funtimecoding/soil/pkg/salt/types/outline_entry"
)

func (r *Reader) root(e *outline_entry.Entry) {
	r.fileReferences(e)
	key, _, isKey := markup_outline.MappingKey(e.Content)

	switch {
	case !isKey:
		r.section = constant.ReaderSectionNone
	case key == constant.IncludeKey:
		r.section = constant.ReaderSectionInclude
	default:
		r.section = constant.ReaderSectionState
		r.state = markup_outline.Unquote(key)
		r.declared = r.add(
			constant.EdgeKindState,
			"",
			r.state,
			e.Guards,
			e.Line,
		)
	}

	for _, c := range e.Children {
		r.nested(c, nil)
	}
}

package state_reader

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/markup_outline"
	"github.com/funtimecoding/soil/pkg/salt/types/list_header"
	"github.com/funtimecoding/soil/pkg/salt/types/outline_entry"
)

func (r *Reader) nested(
	e *outline_entry.Entry,
	header *list_header.Header,
) {
	r.fileReferences(e)
	item, isItem := markup_outline.ListValue(e.Content)

	switch {
	case r.section == constant.ReaderSectionInclude && isItem:
		r.includeItem(item, e)
	case r.section == constant.ReaderSectionState && isItem:
		header = r.stateItem(item, e, header)
	case r.section == constant.ReaderSectionState:
		if m := constant.Function.FindStringSubmatch(e.Content); m != nil {
			r.declared.Modules = append(r.declared.Modules, m[1])
		}
	}

	for _, c := range e.Children {
		r.nested(c, header)
	}
}

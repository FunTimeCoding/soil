package state_reader

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/markup_outline"
	"github.com/funtimecoding/soil/pkg/salt/types/list_header"
	"github.com/funtimecoding/soil/pkg/salt/types/outline_entry"
)

func (r *Reader) target(
	key string,
	value string,
	isKey bool,
	item string,
	e *outline_entry.Entry,
	header *list_header.Header,
) {
	module := header.Module
	name := markup_outline.Unquote(item)

	if isKey && value != "" {
		module = key
		name = markup_outline.Unquote(value)
	}

	if name == "" {
		return
	}

	requisite := r.add(
		constant.EdgeKindRequisite,
		r.state,
		name,
		e.Guards,
		e.Line,
	)
	requisite.Module = module
	requisite.Requisite = header.Requisite
	requisite.Incoming = header.Incoming
}

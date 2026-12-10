package state_reader

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/markup_outline"
	"github.com/funtimecoding/soil/pkg/salt/types/list_header"
	"github.com/funtimecoding/soil/pkg/salt/types/outline_entry"
)

func (r *Reader) stateItem(
	item string,
	e *outline_entry.Entry,
	header *list_header.Header,
) *list_header.Header {
	key, value, isKey := markup_outline.MappingKey(item)

	if header != nil && header.Module == constant.NamesKey {
		name := markup_outline.Unquote(item)

		if isKey {
			name = markup_outline.Unquote(key)
		}

		r.declared.Names = append(r.declared.Names, name)

		return header
	}

	if header != nil {
		r.target(key, value, isKey, item, e, header)

		return header
	}

	if !isKey {
		return nil
	}

	switch {
	case key == constant.NameKey && value != "":
		r.declared.Names = append(
			r.declared.Names,
			markup_outline.Unquote(value),
		)

		return nil
	case key == constant.NamesKey && value == "":
		return list_header.New(e.Indent, "", false, constant.NamesKey)
	}

	if requisite, incoming, found := parseRequisite(key); found && value == "" {
		return list_header.New(e.Indent, requisite, incoming, "")
	}

	if key != constant.SlsModule {
		return nil
	}

	if value == "" {
		return list_header.New(e.Indent, "", false, constant.SlsModule)
	}

	sls := r.add(
		constant.EdgeKindRequisite,
		r.state,
		markup_outline.Unquote(value),
		e.Guards,
		e.Line,
	)
	sls.Module = constant.SlsModule

	return nil
}

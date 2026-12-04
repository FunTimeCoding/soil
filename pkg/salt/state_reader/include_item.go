package state_reader

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/markup_outline"
	"github.com/funtimecoding/soil/pkg/salt/types/outline_entry"
	"strings"
)

func (r *Reader) includeItem(
	item string,
	e *outline_entry.Entry,
) {
	if strings.Contains(item, ": ") {
		return
	}

	target := markup_outline.Unquote(
		strings.TrimSuffix(item, constant.ColonSign),
	)

	if target != "" {
		r.add(constant.EdgeKindInclude, "", target, e.Guards, e.Line)
	}
}

package state_reader

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/expression"
	"github.com/funtimecoding/soil/pkg/salt/types/outline_tag"
)

func (r *Reader) tag(t *outline_tag.Tag) {
	n := t.Node
	expressions := []*expression.Expression{n.Expression, n.Target, n.Condition}
	expressions = append(expressions, n.Arguments...)
	expressions = append(expressions, n.Defaults...)

	for _, e := range expressions {
		for _, value := range stringConstants(e) {
			for _, m := range constant.FileReference.FindAllStringSubmatch(value, -1) {
				r.add(constant.EdgeKindFile, "", m[1], t.Guards, n.Line)
			}
		}
	}

	switch n.Kind {
	case constant.NodeKindInclude,
		constant.NodeKindImport,
		constant.NodeKindSelectiveImport,
		constant.NodeKindSaltImport:
		r.add(
			constant.EdgeKindTemplate,
			"",
			pattern(n.Expression),
			t.Guards,
			n.Line,
		)
	}
}

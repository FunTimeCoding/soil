package decision_page

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
	"github.com/funtimecoding/soil/pkg/web/component/entry"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
)

func inputForm(
	d *decision.Decision,
	alert string,
) gomponents.Node {
	return entry.New(
		actionPath(constant.DecidePath, d.Identifier, constant.InputKindOther),
		"Decide",
	).
		Swap(target(d.Identifier), webConstant.SwapOuter).
		Inline().
		Alert(alert).
		Text(constant.ValueParameter, "Input", "").
		Placeholder("something else, or a constraint").
		Alternative(
			actionPath(
				constant.DecidePath,
				d.Identifier,
				constant.InputKindConstraint,
			),
			"You decide, within this",
		).
		Node()
}

package session_page

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/web/component/action"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
)

func toggle(
	identifier string,
	mark string,
	name string,
	lit bool,
) gomponents.Node {
	state := constant.ToggleChecked
	class := webConstant.OutlineClass

	if lit {
		state = constant.ToggleUnchecked
		class = ""
	}

	return action.New(ActionPath(identifier, constant.ToggleAction), name).
		Small().
		Hidden(constant.ToggleField, name).
		Hidden(constant.ToggleState, state).
		ButtonClass(class).
		Swap(join.Empty("#", mark), webConstant.SwapOuter).
		Node()
}

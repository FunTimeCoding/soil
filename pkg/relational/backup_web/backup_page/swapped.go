package backup_page

import (
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/web/component/action"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
)

func swapped(
	path string,
	label string,
	instance string,
) *action.Action {
	return action.New(path, label).
		Swap(join.Empty("#", constant.BackupsMark), webConstant.SwapOuter).
		Hidden(constant.InstanceField, instance).
		Small()
}

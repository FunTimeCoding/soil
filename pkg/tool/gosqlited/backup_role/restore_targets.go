package backup_role

import (
	relationalConstant "github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/relational/types/restore_target"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
)

func (r *Role) RestoreTargets() []*restore_target.Target {
	return []*restore_target.Target{
		restore_target.New(
			relationalConstant.RestoreInPlace,
			constant.RestoreLabel,
			constant.RestoreConfirm,
		),
	}
}

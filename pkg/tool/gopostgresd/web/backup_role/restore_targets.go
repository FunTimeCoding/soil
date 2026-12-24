package backup_role

import (
	relationalConstant "github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/relational/types/restore_target"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/constant"
)

func (r *Role) RestoreTargets() []*restore_target.Target {
	return []*restore_target.Target{
		restore_target.New(
			relationalConstant.RestoreCopy,
			constant.RestoreCopyLabel,
			constant.RestoreCopyConfirm,
		),
		restore_target.New(
			relationalConstant.RestoreReplace,
			constant.RestoreReplaceLabel,
			constant.RestoreReplaceConfirm,
		),
	}
}

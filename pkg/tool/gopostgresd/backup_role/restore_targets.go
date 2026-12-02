package backup_role

import (
	relationalConstant "github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/relational/types/restore_target"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/constant"
)

func (r *Role) RestoreTargets() []*restore_target.Target {
	return []*restore_target.Target{
		restore_target.New(
			relationalConstant.RestoreBeside,
			constant.RestoreBesideLabel,
			constant.RestoreBesideConfirm,
		),
		restore_target.New(
			relationalConstant.RestoreInPlace,
			constant.RestoreInPlaceLabel,
			constant.RestoreInPlaceConfirm,
		),
	}
}

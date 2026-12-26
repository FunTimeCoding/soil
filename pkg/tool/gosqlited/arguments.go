package gosqlited

import (
	"github.com/funtimecoding/soil/pkg/argument"
	relationalConstant "github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"path/filepath"
)

func Arguments(a *argument.Instance) {
	a.Web()
	a.OptionalMetric()
	a.Inventory()
	a.String(
		constant.BackupDirectoryArgument,
		environment.Fallback(
			constant.BackupDirectoryEnvironment,
			filepath.Join(
				constant.Identity.StorageDirectory(system.Home(), false),
				constant.BackupSubdirectory,
			),
		),
		constant.BackupDirectoryUsage,
	)
	a.Duration(
		relationalConstant.BackupKeepArgument,
		relationalConstant.BackupKeepDefault,
		relationalConstant.BackupKeepUsage,
	)
}

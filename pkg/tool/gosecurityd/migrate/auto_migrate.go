package migrate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/flag"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/installed_package"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/open_remediation"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/score"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/score_mirror"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/system"
	"gorm.io/gorm"
)

func AutoMigrate(d *gorm.DB) {
	renameMomentColumns(d)
	errors.Panic(
		d.AutoMigrate(
			flag.Stub(),
			system.Stub(),
			installed_package.Stub(),
			score.Stub(),
			score_mirror.Stub(),
			open_remediation.Stub(),
		),
	)
}

package migrate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/power_state"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"gorm.io/gorm"
)

func AutoMigrate(d *gorm.DB) {
	renameHostSchema(d)
	errors.PanicOnError(d.AutoMigrate(workload.Stub()))
	errors.PanicOnError(d.AutoMigrate(lease.Stub()))
	errors.PanicOnError(d.AutoMigrate(power_state.Stub()))
	errors.PanicOnError(d.AutoMigrate(dependency.Stub()))
	errors.PanicOnError(d.Exec(constant.WorkloadIndex).Error)
	errors.PanicOnError(d.Exec(constant.LeaseIndex).Error)
	errors.PanicOnError(d.Exec(constant.PowerStateIndex).Error)
	errors.PanicOnError(d.Exec(constant.DependencyIndex).Error)
}

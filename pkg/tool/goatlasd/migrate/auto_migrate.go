package migrate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/certificate_endpoint"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/power_state"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"gorm.io/gorm"
)

func AutoMigrate(d *gorm.DB) {
	renameHostSchema(d)
	renameMomentColumns(d)
	errors.Panic(d.AutoMigrate(workload.Stub()))
	errors.Panic(d.AutoMigrate(lease.Stub()))
	errors.Panic(d.AutoMigrate(power_state.Stub()))
	errors.Panic(d.AutoMigrate(dependency.Stub()))
	errors.Panic(d.AutoMigrate(certificate_endpoint.Stub()))
	errors.Panic(d.Exec(constant.WorkloadIndex).Error)
	errors.Panic(d.Exec(constant.LeaseIndex).Error)
	errors.Panic(d.Exec(constant.PowerStateIndex).Error)
	errors.Panic(d.Exec(constant.DependencyIndex).Error)
	errors.Panic(d.Exec(constant.CertificateEndpointIndex).Error)
}

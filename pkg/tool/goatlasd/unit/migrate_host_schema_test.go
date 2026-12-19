package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/power_state"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/unit/schema_tester"
	"testing"
)

func TestMigrationKeepsWorkloadsUnderHostNames(t *testing.T) {
	d := schema_tester.Old(t)
	migrate.AutoMigrate(d)
	migrate.AutoMigrate(d)
	var v []*workload.Workload
	assert.FatalOnError(t, d.Find(&v).Error)
	assert.Count(t, 1, v)
	assert.String(t, "alfa", v[0].Name)
	assert.String(t, "delta", v[0].HostName)
	assert.String(t, "dcim.device", v[0].HostKind)
	assert.False(t, d.Migrator().HasTable(constant.OldWorkloadTable))
	assert.True(
		t,
		d.Migrator().HasIndex(workload.Stub(), constant.WorkloadIndexName),
	)
}

func TestMigrationKeepsLeasesAndPowerStates(t *testing.T) {
	d := schema_tester.Old(t)
	migrate.AutoMigrate(d)
	var leases []*lease.Lease
	assert.FatalOnError(t, d.Find(&leases).Error)
	assert.Count(t, 1, leases)
	assert.String(t, "delta", leases[0].HostName)
	var states []*power_state.PowerState
	assert.FatalOnError(t, d.Find(&states).Error)
	assert.Count(t, 1, states)
	assert.String(t, "asleep", states[0].State)
	assert.String(t, "delta", states[0].HostName)
	assert.False(t, d.Migrator().HasTable(constant.OldLeaseTable))
	assert.False(t, d.Migrator().HasTable(constant.OldPowerStateTable))
}

func TestMigrationMovesDependencyHostToTarget(t *testing.T) {
	d := schema_tester.Old(t)
	migrate.AutoMigrate(d)
	var v []*dependency.Dependency
	assert.FatalOnError(t, d.Find(&v).Error)
	assert.Count(t, 1, v)
	assert.String(t, "echo.internal", v[0].Target)
	assert.String(t, "delta", v[0].HostName)
	assert.False(
		t,
		d.Migrator().HasColumn(dependency.Stub(), constant.OldTargetColumn),
	)
}

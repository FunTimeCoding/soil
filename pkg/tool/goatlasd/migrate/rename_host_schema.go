package migrate

import (
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/power_state"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"gorm.io/gorm"
)

func renameHostSchema(d *gorm.DB) {
	schema.RenameTable(d, constant.OldWorkloadTable, constant.WorkloadTable)
	schema.RenameTable(d, constant.OldLeaseTable, constant.LeaseTable)
	schema.RenameTable(d, constant.OldPowerStateTable, constant.PowerStateTable)
	schema.RenameSequences(
		d,
		map[string]string{
			constant.OldWorkloadSequence:   constant.WorkloadSequence,
			constant.OldLeaseSequence:      constant.LeaseSequence,
			constant.OldPowerStateSequence: constant.PowerStateSequence,
		},
	)
	schema.RenameIndexes(
		d,
		workload.Stub(),
		map[string]string{
			constant.OldWorkloadKey:       constant.WorkloadKey,
			constant.OldWorkloadIndexName: constant.WorkloadIndexName,
		},
	)
	schema.RenameIndexes(
		d,
		lease.Stub(),
		map[string]string{
			constant.OldLeaseKey:       constant.LeaseKey,
			constant.OldLeaseIndexName: constant.LeaseIndexName,
		},
	)
	schema.RenameIndexes(
		d,
		power_state.Stub(),
		map[string]string{
			constant.OldPowerStateKey:       constant.PowerStateKey,
			constant.OldPowerStateIndexName: constant.PowerStateIndexName,
		},
	)
	hostColumns := map[string]string{
		constant.OldHostKindColumn:       constant.HostKindColumn,
		constant.OldHostIdentifierColumn: constant.HostIdentifierColumn,
		constant.OldHostNameColumn:       constant.HostNameColumn,
	}

	for _, m := range []any{
		workload.Stub(),
		lease.Stub(),
		power_state.Stub(),
	} {
		schema.RenameColumns(d, m, hostColumns)
	}

	schema.RenameColumns(
		d,
		dependency.Stub(),
		map[string]string{
			constant.OldHostKindColumn:       constant.HostKindColumn,
			constant.OldHostIdentifierColumn: constant.HostIdentifierColumn,
			constant.OldHostNameColumn:       constant.HostNameColumn,
			constant.OldTargetColumn:         constant.TargetColumn,
		},
	)
}

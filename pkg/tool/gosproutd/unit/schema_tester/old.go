package schema_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/store/decision"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/store/frame"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/store/seed"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/store/turn"
	"gorm.io/gorm"
	"testing"
)

func Old(t *testing.T) *gorm.DB {
	t.Helper()
	d := lite.NewMemory()
	errors.PanicOnError(
		d.AutoMigrate(seed.Stub(), decision.Stub(), frame.Stub(), turn.Stub()),
	)
	created := map[string]string{
		constant.CreateTimeColumn: constant.OldCreateTimeColumn,
	}
	schema.RenameColumns(
		d,
		seed.Stub(),
		map[string]string{
			constant.CreateTimeColumn: constant.OldCreateTimeColumn,
			constant.UpdateTimeColumn: constant.OldUpdateTimeColumn,
			constant.ModifyTimeColumn: constant.OldModifyTimeColumn,
		},
	)
	schema.RenameColumns(
		d,
		decision.Stub(),
		map[string]string{
			constant.CreateTimeColumn:   constant.OldCreateTimeColumn,
			constant.UpdateTimeColumn:   constant.OldUpdateTimeColumn,
			constant.InputTimeColumn:    constant.OldInputTimeColumn,
			constant.ReadTimeColumn:     constant.OldReadTimeColumn,
			constant.PulseTimeColumn:    constant.OldPulseTimeColumn,
			constant.PromptColumn:       constant.OldPromptColumn,
			constant.InputColumn:        constant.OldInputColumn,
			constant.InputKindColumn:    constant.OldInputKindColumn,
			constant.InputChannelColumn: constant.OldInputChannelColumn,
		},
	)
	schema.RenameColumns(d, frame.Stub(), created)
	schema.RenameColumns(d, turn.Stub(), created)

	for _, s := range []string{
		constant.FixtureOldSeedRow,
		constant.FixtureOldDecisionRow,
	} {
		errors.PanicOnError(d.Exec(s).Error)
	}

	return d
}

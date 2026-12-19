package migrate

import (
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/store/decision"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/store/frame"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/store/seed"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/store/turn"
	"gorm.io/gorm"
)

func renameColumns(d *gorm.DB) {
	created := map[string]string{
		constant.OldCreateTimeColumn: constant.CreateTimeColumn,
	}
	schema.RenameColumns(
		d,
		seed.Stub(),
		map[string]string{
			constant.OldCreateTimeColumn: constant.CreateTimeColumn,
			constant.OldUpdateTimeColumn: constant.UpdateTimeColumn,
			constant.OldModifyTimeColumn: constant.ModifyTimeColumn,
		},
	)
	schema.RenameColumns(
		d,
		decision.Stub(),
		map[string]string{
			constant.OldCreateTimeColumn:   constant.CreateTimeColumn,
			constant.OldUpdateTimeColumn:   constant.UpdateTimeColumn,
			constant.OldInputTimeColumn:    constant.InputTimeColumn,
			constant.OldReadTimeColumn:     constant.ReadTimeColumn,
			constant.OldPulseTimeColumn:    constant.PulseTimeColumn,
			constant.OldPromptColumn:       constant.PromptColumn,
			constant.OldInputColumn:        constant.InputColumn,
			constant.OldInputKindColumn:    constant.InputKindColumn,
			constant.OldInputChannelColumn: constant.InputChannelColumn,
		},
	)
	schema.RenameColumns(d, frame.Stub(), created)
	schema.RenameColumns(d, turn.Stub(), created)
}

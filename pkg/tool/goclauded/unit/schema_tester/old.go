package schema_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/completion"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
	"gorm.io/gorm"
	"testing"
)

func Old(t *testing.T) *gorm.DB {
	t.Helper()
	d := lite.NewMemory()
	migrate.AutoMigrate(d)
	schema.RenameColumns(
		d,
		session.Stub(),
		map[string]string{
			constant.StartTimeColumn:        constant.OldStartTimeColumn,
			constant.LastActivityTimeColumn: constant.OldLastActivityTimeColumn,
			constant.LastPromptTimeColumn:   constant.OldLastPromptTimeColumn,
			constant.LastTurnEndTimeColumn:  constant.OldLastTurnEndTimeColumn,
			constant.CloseTimeColumn:        constant.OldCloseTimeColumn,
		},
	)
	schema.RenameColumns(
		d,
		completion.Stub(),
		map[string]string{
			constant.CreateTimeColumn:   constant.OldCreateTimeColumn,
			constant.CompleteTimeColumn: constant.OldCompleteTimeColumn,
		},
	)

	for _, s := range []string{
		constant.FixtureOldSessionRow,
		constant.FixtureOldCompletionRow,
	} {
		errors.PanicOnError(d.Exec(s).Error)
	}

	return d
}

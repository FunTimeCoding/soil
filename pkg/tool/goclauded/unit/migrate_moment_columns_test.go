package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/completion"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/schema_tester"
	"testing"
	"time"
)

func TestMigrationKeepsSessionTimesUnderNewColumns(t *testing.T) {
	d := schema_tester.Old(t)
	migrate.AutoMigrate(d)
	migrate.AutoMigrate(d)
	var v session.Session
	assert.FatalOnError(t, d.First(&v, "identifier = ?", "alfa").Error)
	assert.String(
		t,
		"2026-01-02 03:04:05",
		v.StartTime.UTC().Format(time.DateTime),
	)
	assert.String(
		t,
		"2026-01-03 03:04:05",
		v.LastActivityTime.UTC().Format(time.DateTime),
	)
	assert.FatalNotNil(t, v.CloseTime)
	assert.String(
		t,
		"2026-01-05 03:04:05",
		v.CloseTime.UTC().Format(time.DateTime),
	)
	assert.False(
		t,
		lite.ColumnExists(
			d,
			constant.SessionTable,
			constant.OldStartTimeColumn,
		),
	)
}

func TestMigrationKeepsCompletionTimesUnderNewColumns(t *testing.T) {
	d := schema_tester.Old(t)
	migrate.AutoMigrate(d)
	var v completion.Completion
	assert.FatalOnError(t, d.First(&v).Error)
	assert.String(
		t,
		"2026-01-06 03:04:05",
		v.CreateTime.UTC().Format(time.DateTime),
	)
	assert.String(
		t,
		"2026-01-07 03:04:05",
		v.CompleteTime.UTC().Format(time.DateTime),
	)
	assert.False(
		t,
		lite.ColumnExists(
			d,
			constant.CompletionTable,
			constant.OldCompleteTimeColumn,
		),
	)
}

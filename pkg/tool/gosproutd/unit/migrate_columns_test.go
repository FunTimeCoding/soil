package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/store/decision"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/store/frame"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/store/seed"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/unit/schema_tester"
	"testing"
	"time"
)

func TestMigrationKeepsSeedTimesUnderNewColumns(t *testing.T) {
	d := schema_tester.Old(t)
	migrate.AutoMigrate(d)
	migrate.AutoMigrate(d)
	var v []*seed.Seed
	assert.FatalOnError(t, d.Find(&v).Error)
	assert.Count(t, 1, v)
	assert.String(
		t,
		"2026-01-02 03:04:05",
		v[0].CreateTime.UTC().Format(time.DateTime),
	)
	assert.String(
		t,
		"2026-01-03 03:04:05",
		v[0].UpdateTime.UTC().Format(time.DateTime),
	)
	assert.String(
		t,
		"2026-01-04 03:04:05",
		v[0].ModifyTime.UTC().Format(time.DateTime),
	)
	assert.False(
		t,
		d.Migrator().HasColumn(seed.Stub(), constant.OldModifyTimeColumn),
	)
}

func TestMigrationKeepsDecisionTimesUnderNewColumns(t *testing.T) {
	d := schema_tester.Old(t)
	migrate.AutoMigrate(d)
	var v []*decision.Decision
	assert.FatalOnError(t, d.Find(&v).Error)
	assert.Count(t, 1, v)
	assert.String(
		t,
		"2026-01-05 03:04:05",
		v[0].InputTime.UTC().Format(time.DateTime),
	)
	assert.String(
		t,
		"2026-01-06 03:04:05",
		v[0].ReadTime.UTC().Format(time.DateTime),
	)
	assert.String(
		t,
		"2026-01-07 03:04:05",
		v[0].PulseTime.UTC().Format(time.DateTime),
	)
	assert.False(
		t,
		d.Migrator().HasColumn(decision.Stub(), constant.OldReadTimeColumn),
	)
	assert.False(
		t,
		d.Migrator().HasColumn(frame.Stub(), constant.OldCreateTimeColumn),
	)
}

func TestMigrationKeepsDecisionInputUnderNewColumns(t *testing.T) {
	d := schema_tester.Old(t)
	migrate.AutoMigrate(d)
	var v []*decision.Decision
	assert.FatalOnError(t, d.Find(&v).Error)
	assert.Count(t, 1, v)
	assert.String(t, "echo", v[0].Prompt)
	assert.String(t, "golf", v[0].Input)
	assert.String(t, "choice", string(v[0].InputKind))
	assert.String(t, "queue", string(v[0].InputChannel))
	assert.False(
		t,
		d.Migrator().HasColumn(decision.Stub(), constant.OldPromptColumn),
	)
}

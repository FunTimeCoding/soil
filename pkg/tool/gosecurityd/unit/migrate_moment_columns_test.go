package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/flag"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/system"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/unit/schema_tester"
	"testing"
	"time"
)

func TestMigrationKeepsFlagTimesUnderNewColumns(t *testing.T) {
	d := schema_tester.Old(t)
	migrate.AutoMigrate(d.WithContext(t.Context()))
	migrate.AutoMigrate(d.WithContext(t.Context()))
	var v []*flag.Flag
	assert.NoError(t, d.Find(&v).Error)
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
	assert.False(
		t,
		d.Migrator().HasColumn(flag.Stub(), constant.OldCreateTimeColumn),
	)
}

func TestMigrationKeepsSystemTimesUnderNewColumns(t *testing.T) {
	d := schema_tester.Old(t)
	migrate.AutoMigrate(d.WithContext(t.Context()))
	var v []*system.System
	assert.NoError(t, d.Find(&v).Error)
	assert.Count(t, 1, v)
	assert.String(
		t,
		"2026-01-02 03:04:05",
		v[0].CreateTime.UTC().Format(time.DateTime),
	)
	assert.False(
		t,
		d.Migrator().HasColumn(system.Stub(), constant.OldUpdateTimeColumn),
	)
}

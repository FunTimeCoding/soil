package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/unit/schema_tester"
	"testing"
)

func TestMigrationKeepsMemoryTimesUnderNewColumns(t *testing.T) {
	d := schema_tester.Old(t)
	migrate.AutoMigrate(t.Context(), d)
	migrate.AutoMigrate(t.Context(), d)
	var create, update string
	assert.NoError(
		t,
		d.QueryRow("SELECT create_time, update_time FROM memory").
			Scan(&create, &update),
	)
	assert.String(t, "2026-01-02T03:04:05Z", create)
	assert.String(t, "2026-01-03T03:04:05Z", update)
	_, e := d.Query("SELECT created_at FROM memory")
	assert.Error(t, e)
}

func TestMigrationKeepsVersionAndImpressionTimes(t *testing.T) {
	d := schema_tester.Old(t)
	migrate.AutoMigrate(t.Context(), d)
	var change, impression string
	assert.NoError(
		t,
		d.QueryRow("SELECT change_time FROM memory_version").Scan(&change),
	)
	assert.String(t, "2026-01-04T03:04:05Z", change)
	assert.NoError(
		t,
		d.QueryRow("SELECT create_time FROM impression").Scan(&impression),
	)
	assert.String(t, "2026-01-05T03:04:05Z", impression)
	_, e := d.Query("SELECT created_at FROM memory_relation")
	assert.Error(t, e)
}

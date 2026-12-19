package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store/subscription"
	"testing"
	"time"
)

func TestMigrationKeepsLastEventAndDropsCreate(t *testing.T) {
	d := lite.NewMemory()
	assert.FatalOnError(
		t,
		d.Exec(
			"CREATE TABLE subscription (identifier integer PRIMARY KEY, callsign text, root_identifier text, last_event_at datetime, created_at datetime)",
		).Error,
	)
	assert.FatalOnError(
		t,
		d.Exec(
			"INSERT INTO subscription (identifier, callsign, root_identifier, last_event_at, created_at) VALUES (1, 'alfa', 'bravo', '2026-01-03 03:04:05+00:00', '2026-01-02 03:04:05+00:00')",
		).Error,
	)
	migrate.AutoMigrate(d)
	migrate.AutoMigrate(d)
	var v subscription.Subscription
	assert.FatalOnError(t, d.First(&v).Error)
	assert.String(t, "alfa", v.Callsign)
	assert.String(
		t,
		"2026-01-03 03:04:05",
		v.LastEventTime.UTC().Format(time.DateTime),
	)
	assert.False(
		t,
		d.Migrator().HasColumn(
			subscription.Stub(),
			constant.OldLastEventTimeColumn,
		),
	)
	assert.False(
		t,
		d.Migrator().HasColumn(
			subscription.Stub(),
			constant.DroppedCreateColumn,
		),
	)
}

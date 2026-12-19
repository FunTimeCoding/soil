package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/store/subscription"
	"testing"
)

func TestMigrationDropsSubscriptionCreateColumn(t *testing.T) {
	d := lite.NewMemory()
	assert.FatalOnError(
		t,
		d.Exec(
			"CREATE TABLE subscription (identifier integer PRIMARY KEY, callsign text, created_at datetime)",
		).Error,
	)
	assert.FatalOnError(
		t,
		d.Exec(
			"INSERT INTO subscription (identifier, callsign, created_at) VALUES (1, 'alfa', '2026-01-02 03:04:05+00:00')",
		).Error,
	)
	migrate.AutoMigrate(d)
	migrate.AutoMigrate(d)
	var v subscription.Subscription
	assert.FatalOnError(t, d.First(&v).Error)
	assert.String(t, "alfa", v.Callsign)
	assert.False(
		t,
		d.Migrator().HasColumn(
			subscription.Stub(),
			constant.DroppedCreateColumn,
		),
	)
}

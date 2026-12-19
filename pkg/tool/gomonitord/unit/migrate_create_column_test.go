package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/store/claim"
	"testing"
)

func TestMigrationDropsClaimCreateColumn(t *testing.T) {
	d := lite.NewMemory()
	assert.FatalOnError(
		t,
		d.Exec(
			"CREATE TABLE claims (id integer PRIMARY KEY, item text NOT NULL, owner text NOT NULL, created_at datetime)",
		).Error,
	)
	assert.FatalOnError(
		t,
		d.Exec(
			"INSERT INTO claims (id, item, owner, created_at) VALUES (1, 'alfa', 'bravo', '2026-01-02 03:04:05+00:00')",
		).Error,
	)
	migrate.AutoMigrate(d)
	migrate.AutoMigrate(d)
	var v claim.Claim
	assert.FatalOnError(t, d.First(&v).Error)
	assert.String(t, "bravo", v.Owner)
	assert.False(t, d.Migrator().HasColumn(&v, constant.DroppedCreateColumn))
}

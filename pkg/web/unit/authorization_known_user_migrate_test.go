package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/web/authorization/known_user/migrate"
	"github.com/funtimecoding/soil/pkg/web/authorization/known_user/model/user"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"testing"
	"time"
)

func TestKnownUserMigrationKeepsLastVisit(t *testing.T) {
	d := lite.NewMemory()
	assert.NoError(
		t,
		d.Exec(
			"CREATE TABLE known_users (subject text PRIMARY KEY, name text, seen_at datetime)",
		).Error,
	)
	assert.NoError(
		t,
		d.Exec(
			"INSERT INTO known_users (subject, name, seen_at) VALUES ('alfa', 'bravo', '2026-01-02 03:04:05+00:00')",
		).Error,
	)
	migrate.AutoMigrate(d)
	migrate.AutoMigrate(d)
	var v user.User
	assert.NoError(t, d.First(&v).Error)
	assert.String(
		t,
		"2026-01-02 03:04:05",
		v.LastVisitTime.UTC().Format(time.DateTime),
	)
	assert.False(
		t,
		lite.ColumnExists(
			d,
			constant.KnownUserTable,
			constant.OldKnownUserLastVisitColumn,
		),
	)
}

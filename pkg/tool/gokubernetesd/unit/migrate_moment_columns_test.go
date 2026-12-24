package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/store"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/store/mute_rule"
	"testing"
	"time"
)

func TestMigrationKeepsMuteRuleCreateTime(t *testing.T) {
	d := lite.NewMemory()
	assert.NoError(
		t,
		d.Exec(
			"CREATE TABLE mute_rule (identifier integer PRIMARY KEY, reason text, created_at datetime)",
		).Error,
	)
	assert.NoError(
		t,
		d.Exec(
			"INSERT INTO mute_rule (identifier, reason, created_at) VALUES (1, 'alfa', '2026-01-02 03:04:05+00:00')",
		).Error,
	)
	migrate.AutoMigrate(d.WithContext(t.Context()))
	migrate.AutoMigrate(d.WithContext(t.Context()))
	s := store.New(d)
	v, e := s.MuteRules(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 1, v)
	assert.String(
		t,
		"2026-01-02 03:04:05",
		v[0].CreateTime.UTC().Format(time.DateTime),
	)
	assert.False(
		t,
		d.Migrator().HasColumn(mute_rule.Stub(), constant.OldCreateTimeColumn),
	)
}

package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/authentication_session"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/used_nonce"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/schema_tester"
	"testing"
	"time"
)

func TestMigrationKeepsAuthenticationSessionTimes(t *testing.T) {
	d := schema_tester.Old(t)
	migrate.AutoMigrate(d)
	migrate.AutoMigrate(d)
	var v authentication_session.AuthenticationSession
	assert.FatalOnError(t, d.First(&v, "identifier = ?", "alfa").Error)
	assert.String(
		t,
		"2026-01-02 03:04:05",
		v.AuthenticationTime.UTC().Format(time.DateTime),
	)
	assert.String(
		t,
		"2026-01-03 03:04:05",
		v.LastUseTime.UTC().Format(time.DateTime),
	)
	assert.String(
		t,
		"2026-01-04 03:04:05",
		v.CreateTime.UTC().Format(time.DateTime),
	)
}

func TestMigrationMovesNonceExpiryAndItsIndex(t *testing.T) {
	d := schema_tester.Old(t)
	migrate.AutoMigrate(d)
	var v used_nonce.UsedNonce
	assert.FatalOnError(t, d.First(&v).Error)
	assert.String(
		t,
		"2026-01-05 03:04:05",
		v.ExpireTime.UTC().Format(time.DateTime),
	)
	m := d.Migrator()
	assert.True(t, m.HasIndex(used_nonce.Stub(), constant.UsedNonceExpireIndex))
	assert.False(
		t,
		m.HasIndex(used_nonce.Stub(), constant.OldUsedNonceExpireIndex),
	)
}

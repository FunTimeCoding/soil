package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/unit/base"
	"testing"
)

func TestClientBackupRoundTrip(t *testing.T) {
	c := base.New(t).Client()
	b, e := c.CreateBackup(t.Context(), client.CreateBackupJSONRequestBody{})
	assert.FatalOnError(t, e)
	assert.FatalNotNil(t, b.Tables)
	assert.Integer(t, 3, *b.Tables)
	listed, f := c.ListBackups(t.Context(), &client.ListBackupsParams{})
	assert.FatalOnError(t, f)
	assert.Count(t, 1, listed.Backups)
	r, g := c.RestoreBackup(
		t.Context(),
		b.Name,
		client.RestoreBackupJSONRequestBody{},
	)
	assert.FatalOnError(t, g)
	assert.String(t, "alfa", r.Instance)
	assert.FatalOnError(
		t,
		c.DeleteBackup(t.Context(), b.Name, &client.DeleteBackupParams{}),
	)
	empty, h := c.ListBackups(t.Context(), &client.ListBackupsParams{})
	assert.FatalOnError(t, h)
	assert.Count(t, 0, empty.Backups)
}

func TestClientRestoreRefusalNamesHolder(t *testing.T) {
	s := base.New(t)
	c := s.Client()
	b, e := c.CreateBackup(t.Context(), client.CreateBackupJSONRequestBody{})
	assert.FatalOnError(t, e)
	s.Held.Hold(4242, "gomemoryd")
	_, f := c.RestoreBackup(
		t.Context(),
		b.Name,
		client.RestoreBackupJSONRequestBody{},
	)
	assert.FatalNotNil(t, f)
	assert.True(t, conflict.Is(f))
	assert.StringContains(t, "4242 gomemoryd", f.Error())
}

func TestModelContextRestoreRefusalNamesHolder(t *testing.T) {
	s := base.New(t)
	c := s.Tools()
	b, e := s.Backup().Create(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	s.Held.Hold(4242, "gomemoryd")
	assert.StringContains(
		t,
		"4242 gomemoryd",
		c.MustCallToolError(
			constant.RestoreBackup,
			map[string]any{constant.BackupParameter: b.Name},
		),
	)
}

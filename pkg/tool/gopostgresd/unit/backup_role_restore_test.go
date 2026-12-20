package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	relationalConstant "github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/web/backup_role"
	"testing"
)

func TestRoleRestoreBesideLeavesLiveDatabase(t *testing.T) {
	s := service_tester.New(t)
	b, e := s.Backup().Create(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	into, f := backup_role.New(s.Backup(), s.Inventory()).Restore(
		t.Context(),
		"alfa",
		b.Name,
		relationalConstant.RestoreBeside,
	)
	assert.FatalOnError(t, f)
	assert.String(t, "alfa_restore_2030-01-02T03-04-05", into)
	assert.Count(t, 1, s.Dump.Restored)
	assert.String(
		t,
		"alfa_restore_2030-01-02T03-04-05",
		s.Dump.Restored[0].Database,
	)
	assert.False(t, s.Dump.Restored[0].Clean)
}

func TestRoleRestoreReplaceReplacesLiveDatabase(t *testing.T) {
	s := service_tester.New(t)
	b, e := s.Backup().Create(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	into, f := backup_role.New(s.Backup(), s.Inventory()).Restore(
		t.Context(),
		"alfa",
		b.Name,
		relationalConstant.RestoreReplace,
	)
	assert.FatalOnError(t, f)
	assert.String(t, "alfa", into)
	assert.Count(t, 1, s.Dump.Restored)
	assert.String(t, "alfa", s.Dump.Restored[0].Database)
	assert.True(t, s.Dump.Restored[0].Clean)
}

func TestRoleRestoreReplaceUnknownInstance(t *testing.T) {
	s := service_tester.New(t)
	_, e := backup_role.New(s.Backup(), s.Inventory()).Restore(
		t.Context(),
		"zulu",
		"2030-01-02T03-04-05",
		relationalConstant.RestoreReplace,
	)
	assert.True(t, not_found.Is(e))
}

func TestRoleRestoreUnofferedTargetRefused(t *testing.T) {
	s := service_tester.New(t)
	b, e := s.Backup().Create(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	_, f := backup_role.New(s.Backup(), s.Inventory()).Restore(
		t.Context(),
		"alfa",
		b.Name,
		"",
	)
	assert.True(t, validation.Is(f))
	assert.Count(t, 0, s.Dump.Restored)
}

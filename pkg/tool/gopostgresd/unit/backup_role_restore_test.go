package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	relationalConstant "github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/backup_role"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/unit/service_tester"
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

func TestRoleRestoreInPlaceReplacesLiveDatabase(t *testing.T) {
	s := service_tester.New(t)
	b, e := s.Backup().Create(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	into, f := backup_role.New(s.Backup(), s.Inventory()).Restore(
		t.Context(),
		"alfa",
		b.Name,
		relationalConstant.RestoreInPlace,
	)
	assert.FatalOnError(t, f)
	assert.String(t, "alfa", into)
	assert.Count(t, 1, s.Dump.Restored)
	assert.String(t, "alfa", s.Dump.Restored[0].Database)
	assert.True(t, s.Dump.Restored[0].Clean)
}

func TestRoleRestoreInPlaceUnknownInstance(t *testing.T) {
	s := service_tester.New(t)
	_, e := backup_role.New(s.Backup(), s.Inventory()).Restore(
		t.Context(),
		"zulu",
		"2030-01-02T03-04-05",
		relationalConstant.RestoreInPlace,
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

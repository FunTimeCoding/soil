package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/unit/service_tester"
	"os"
	"path/filepath"
	"testing"
)

func TestCreateBackupWritesCheckedSnapshot(t *testing.T) {
	s := service_tester.New(t)
	b, e := s.Backup().Create(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	assert.String(t, "2030-01-02T03-05-05", b.Name)
	assert.Integer(t, 3, b.Tables)
	assert.Integer(t, 64, len(b.Checksum))
	path := filepath.Join(
		s.BackupDirectory,
		"alfa",
		"2030-01-02T03-05-05.sqlite",
	)
	assert.Integer(t, 2, s.CountFile(path, "pet"))
	assert.True(t, system.FileExists(join.Empty(path, ".sha256")))
}

func TestListBackupsNewestFirst(t *testing.T) {
	s := service_tester.New(t)
	_, e := s.Backup().Create(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	_, f := s.Backup().Create(t.Context(), "alfa")
	assert.FatalOnError(t, f)
	v, g := s.Backup().List("alfa")
	assert.FatalOnError(t, g)
	assert.Count(t, 2, v)
	assert.String(t, "2030-01-02T03-06-05", v[0].Name)
	assert.String(t, "2030-01-02T03-05-05", v[1].Name)
}

func TestDeleteBackupRemovesFileAndChecksum(t *testing.T) {
	s := service_tester.New(t)
	b, e := s.Backup().Create(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	assert.FatalOnError(t, s.Backup().Delete("alfa", b.Name))
	v, f := s.Backup().List("alfa")
	assert.FatalOnError(t, f)
	assert.Count(t, 0, v)
	entries, g := os.ReadDir(filepath.Join(s.BackupDirectory, "alfa"))
	assert.FatalOnError(t, g)
	assert.Count(t, 0, entries)
}

func TestRestoreBringsBackupBack(t *testing.T) {
	s := service_tester.New(t)
	b, e := s.Backup().Create(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	_, f := s.Query().Query(t.Context(), "alfa", "DELETE FROM pet")
	assert.FatalOnError(t, f)
	path, g := s.Backup().Restore(t.Context(), "alfa", b.Name)
	assert.FatalOnError(t, g)
	assert.String(t, s.Path("alfa"), path)
	assert.Integer(t, 2, s.Count("alfa", "pet"))
	assert.String(t, "wal", s.JournalMode("alfa"))
	v, h := s.Query().Query(t.Context(), "alfa", "SELECT count(*) FROM pet")
	assert.FatalOnError(t, h)
	assert.Any(t, int64(2), v.Rows[0][0])
}

func TestRestoreDiscardsStaleLog(t *testing.T) {
	s := service_tester.New(t)
	b, e := s.Backup().Create(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	s.LeaveStaleLog("alfa")
	_, f := s.Backup().Restore(t.Context(), "alfa", b.Name)
	assert.FatalOnError(t, f)
	assert.Integer(t, 2, s.Count("alfa", "pet"))
}

func TestRestoreRefusedWhileStoreHeld(t *testing.T) {
	s := service_tester.New(t)
	b, e := s.Backup().Create(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	_, f := s.Query().Query(t.Context(), "alfa", "DELETE FROM pet")
	assert.FatalOnError(t, f)
	s.Held.Hold(4242, "gomemoryd")
	_, g := s.Backup().Restore(t.Context(), "alfa", b.Name)
	assert.True(t, conflict.Is(g))
	assert.StringContains(t, "4242 gomemoryd", g.Error())
	assert.Integer(t, 0, s.Count("alfa", "pet"))
}

func TestRestoreAsksAboutStoreAndItsSidecars(t *testing.T) {
	s := service_tester.New(t)
	b, e := s.Backup().Create(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	_, f := s.Backup().Restore(t.Context(), "alfa", b.Name)
	assert.FatalOnError(t, f)
	path := s.Path("alfa")
	assert.Count(t, 1, s.Held.Asked)

	for _, asked := range s.Held.Asked {
		assert.Strings(
			t,
			[]string{path, join.Empty(path, "-wal"), join.Empty(path, "-shm")},
			asked,
		)
	}
}

func TestRestoreRefusesBackupFailingChecksum(t *testing.T) {
	s := service_tester.New(t)
	b, e := s.Backup().Create(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	path := filepath.Join(
		s.BackupDirectory,
		"alfa",
		join.Empty(b.Name, constant.BackupExtension),
	)
	f, g := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	assert.FatalOnError(t, g)
	_, h := f.Write([]byte("tampered"))
	assert.FatalOnError(t, h)
	assert.FatalOnError(t, f.Close())
	_, i := s.Backup().Restore(t.Context(), "alfa", b.Name)
	assert.True(t, unexpected.Is(i))
	assert.Count(t, 0, s.Held.Asked)
}

func TestRestoreRefusesNameOutsideLayout(t *testing.T) {
	_, e := service_tester.New(t).Backup().Restore(
		t.Context(),
		"alfa",
		"../alfa",
	)
	assert.True(t, validation.Is(e))
}

func TestRestoreUnknownBackupNotFound(t *testing.T) {
	_, e := service_tester.New(t).Backup().Restore(
		t.Context(),
		"alfa",
		"2030-01-02T03-04-05",
	)
	assert.True(t, not_found.Is(e))
}

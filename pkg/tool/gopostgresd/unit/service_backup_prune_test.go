package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/unit/service_tester"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBackupPrunesWhatIsPastKeepWindow(t *testing.T) {
	s := service_tester.New(t)
	s.Keep = 7 * 24 * time.Hour
	directory := filepath.Join(s.Directory, "alfa")
	assert.FatalOnError(t, os.MkdirAll(directory, 0o750))

	for _, name := range []string{
		"2029-12-20T00-00-00.dump",
		"2029-12-20T00-00-00.dump.sha256",
		"2029-12-30T00-00-00.dump",
	} {
		assert.FatalOnError(
			t,
			os.WriteFile(filepath.Join(directory, name), []byte("older"), 0o640),
		)
	}

	b, e := s.Backup().Create(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{"2029-12-20T00-00-00"}, b.Pruned)
	listed, f := s.Backup().List("alfa")
	assert.FatalOnError(t, f)
	assert.Count(t, 2, listed)
	assert.String(t, "2030-01-02T03-04-05", listed[0].Name)
	assert.String(t, "2029-12-30T00-00-00", listed[1].Name)
	assert.False(
		t,
		system.FileExists(
			filepath.Join(directory, "2029-12-20T00-00-00.dump.sha256"),
		),
	)
}

func TestBackupWithoutKeepWindowPrunesNothing(t *testing.T) {
	s := service_tester.New(t)
	directory := filepath.Join(s.Directory, "alfa")
	assert.FatalOnError(t, os.MkdirAll(directory, 0o750))
	assert.FatalOnError(
		t,
		os.WriteFile(
			filepath.Join(directory, "2029-01-01T00-00-00.dump"),
			[]byte("older"),
			0o640,
		),
	)
	b, e := s.Backup().Create(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	assert.Count(t, 0, b.Pruned)
	listed, f := s.Backup().List("alfa")
	assert.FatalOnError(t, f)
	assert.Count(t, 2, listed)
}

func TestPrunePassRemovesEveryBackupPastKeepWindow(t *testing.T) {
	s := service_tester.New(t)
	s.Keep = 7 * 24 * time.Hour
	directory := filepath.Join(s.Directory, "alfa")
	assert.FatalOnError(t, os.MkdirAll(directory, 0o750))

	for _, name := range []string{
		"2029-12-20T00-00-00.dump",
		"2029-12-24T00-00-00.dump",
		"2029-12-30T00-00-00.dump",
	} {
		assert.FatalOnError(
			t,
			os.WriteFile(filepath.Join(directory, name), []byte("older"), 0o640),
		)
	}

	assert.Count(t, 0, s.Backup().Prune(t.Context()))
	listed, e := s.Backup().List("alfa")
	assert.FatalOnError(t, e)
	assert.Count(t, 1, listed)
	assert.String(t, "2029-12-30T00-00-00", listed[0].Name)
}

func TestPrunePassRemovesNewestPastKeepWindow(t *testing.T) {
	s := service_tester.New(t)
	s.Keep = 7 * 24 * time.Hour
	directory := filepath.Join(s.Directory, "alfa")
	assert.FatalOnError(t, os.MkdirAll(directory, 0o750))
	assert.FatalOnError(
		t,
		os.WriteFile(
			filepath.Join(directory, "2029-12-20T00-00-00.dump"),
			[]byte("older"),
			0o640,
		),
	)
	assert.Count(t, 0, s.Backup().Prune(t.Context()))
	listed, e := s.Backup().List("alfa")
	assert.FatalOnError(t, e)
	assert.Count(t, 0, listed)
}

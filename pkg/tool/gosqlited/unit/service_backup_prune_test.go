package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/unit/service_tester"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSnapshotPrunesWhatIsPastKeepWindow(t *testing.T) {
	s := service_tester.New(t)
	s.Keep = 7 * 24 * time.Hour
	directory := filepath.Join(s.BackupDirectory, "alfa")
	assert.FatalOnError(t, os.MkdirAll(directory, 0o750))

	for _, name := range []string{
		"2029-12-20T00-00-00.sqlite",
		"2029-12-30T00-00-00.sqlite",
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
	assert.String(t, "2029-12-30T00-00-00", listed[1].Name)
}

func TestPrunePassRemovesEverySnapshotPastKeepWindow(t *testing.T) {
	s := service_tester.New(t)
	s.Keep = 7 * 24 * time.Hour
	directory := filepath.Join(s.BackupDirectory, "alfa")
	assert.FatalOnError(t, os.MkdirAll(directory, 0o750))

	for _, name := range []string{
		"2029-12-20T00-00-00.sqlite",
		"2029-12-30T00-00-00.sqlite",
	} {
		assert.FatalOnError(
			t,
			os.WriteFile(filepath.Join(directory, name), []byte("older"), 0o640),
		)
	}

	assert.Count(t, 0, s.Backup().Prune())
	listed, e := s.Backup().List("alfa")
	assert.FatalOnError(t, e)
	assert.Count(t, 1, listed)
	assert.String(t, "2029-12-30T00-00-00", listed[0].Name)
}

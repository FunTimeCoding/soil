package archive_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"os"
	"path/filepath"
	"testing"
)

func Directory(t *testing.T) string {
	t.Helper()
	result := t.TempDir()
	system.MakeDirectory(
		filepath.Join(
			result,
			systemConstant.Temporary,
			"alfa",
			systemConstant.LinuxAMD64,
		),
	)
	assert.FatalOnError(
		t,
		os.WriteFile(
			filepath.Join(
				result,
				systemConstant.Temporary,
				"alfa-linux-amd64.zip",
			),
			[]byte("bravo"),
			0o600,
		),
	)

	return result
}

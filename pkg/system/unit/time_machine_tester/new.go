package time_machine_tester

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()
	result := &Tester{t: t, directory: t.TempDir()}
	t.Setenv(
		constant.PathEnvironment,
		join.Empty(result.directory, ":/usr/bin:/bin"),
	)

	return result
}

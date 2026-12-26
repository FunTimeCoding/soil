package dump_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/external/dump_program"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/types/postgres_instance"
	"path/filepath"
	"testing"
)

func Failing(
	t *testing.T,
	stderr string,
) error {
	t.Helper()
	i := postgres_instance.Instance{
		Name:     "alfa",
		Host:     "server.test",
		Port:     5432,
		User:     "alfa",
		Database: "alfa",
	}

	return dump_program.New(
		"sh",
		"-c",
		"printf '%s\\n' \"$0\" >&2; exit 1",
		stderr,
	).Dump(t.Context(), &i, filepath.Join(t.TempDir(), "alfa.dump"))
}

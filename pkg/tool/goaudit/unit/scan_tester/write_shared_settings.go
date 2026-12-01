package scan_tester

import (
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func WriteSharedSettings(
	base string,
	settings string,
) {
	system.MakeDirectory(filepath.Join(base, ".claude"))
	system.WriteFile(
		filepath.Join(base, ".claude", "settings.json"),
		[]byte(settings),
		0644,
	)
}

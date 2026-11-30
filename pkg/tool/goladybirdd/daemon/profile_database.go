package daemon

import (
	browserConstant "github.com/funtimecoding/soil/pkg/browser/constant"
	"path/filepath"
)

func profileDatabase(profile string) string {
	if profile == "" {
		return ""
	}

	return filepath.Join(
		profile,
		browserConstant.LadybirdStorageDirectory,
		browserConstant.LadybirdDatabaseFile,
	)
}

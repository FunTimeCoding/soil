package transcript

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func settingsPaths(
	home string,
	project string,
) []string {
	return []string{
		filepath.Join(
			project,
			generativeConstant.SettingsDirectory,
			generativeConstant.SettingsFile,
		),
		filepath.Join(
			project,
			generativeConstant.SettingsDirectory,
			generativeConstant.SharedSettingsFile,
		),
		system.HomePath(
			home,
			generativeConstant.SettingsDirectory,
			generativeConstant.SharedSettingsFile,
		),
	}
}

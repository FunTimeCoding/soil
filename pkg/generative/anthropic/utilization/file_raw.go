package utilization

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/system"
)

func fileRaw(home string) string {
	path := system.HomePath(
		home,
		constant.ClaudeDirectory,
		constant.ClaudeCredentialFile,
	)

	if !system.FileExists(path) {
		return ""
	}

	return system.ReadFileUnsafe(path)
}

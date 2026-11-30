package utilization

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func fileRaw(home string) string {
	directory := system.HomePath(home, constant.ClaudeDirectory)

	if !system.FileExists(filepath.Join(directory, constant.ClaudeCredentialFile)) {
		return ""
	}

	return system.MustReadFile(directory, constant.ClaudeCredentialFile)
}

package gomodule

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func containerFileName(directory string) string {
	if system.FileExists(filepath.Join(directory, soil.ContainerFile)) {
		return soil.ContainerFile
	}

	if system.FileExists(filepath.Join(directory, soil.DockerFile)) {
		return soil.DockerFile
	}

	return ""
}

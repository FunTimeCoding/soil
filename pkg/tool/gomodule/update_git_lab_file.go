package gomodule

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/project"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func updateGitLabFile(
	directory string,
	goVersion string,
) {
	path := filepath.Join(directory, soil.GitLabFile)

	if !system.FileExists(path) {
		return
	}

	system.SaveFile(
		path,
		project.ReplaceGoImageVersion(
			system.MustReadFile(directory, soil.GitLabFile),
			goVersion,
		),
	)
}

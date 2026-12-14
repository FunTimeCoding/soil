package gomodule

import (
	"github.com/coreos/go-semver/semver"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/project"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func updateGitLabFile(
	directory string,
	v *semver.Version,
) {
	path := filepath.Join(directory, soil.GitLabFile)

	if !system.FileExists(path) {
		return
	}

	system.SaveFile(
		path,
		project.RaiseGolangVersion(
			system.MustReadFile(directory, soil.GitLabFile),
			v,
		),
	)
}

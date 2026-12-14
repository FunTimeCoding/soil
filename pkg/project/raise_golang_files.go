package project

import (
	"github.com/coreos/go-semver/semver"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func RaiseGolangFiles(
	directory string,
	paths []string,
	v *semver.Version,
) {
	for _, p := range paths {
		system.SaveFile(
			filepath.Join(directory, p),
			RaiseGolangVersion(system.MustReadFile(directory, p), v),
		)
	}
}

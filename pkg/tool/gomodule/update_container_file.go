package gomodule

import (
	"github.com/coreos/go-semver/semver"
	"github.com/funtimecoding/soil/pkg/github"
	githubConstant "github.com/funtimecoding/soil/pkg/github/constant"
	"github.com/funtimecoding/soil/pkg/github/release"
	"github.com/funtimecoding/soil/pkg/project"
	semverTrim "github.com/funtimecoding/soil/pkg/semver"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func updateContainerFile(
	directory string,
	v *semver.Version,
	token string,
) {
	file := containerFileName(directory)

	if file == "" {
		return
	}

	d := project.ReplaceGoFromVersion(
		system.MustReadFile(directory, file),
		v.String(),
	)
	c := github.New(token)
	defer c.Close()

	if r := release.LatestCompatible(
		c.MustReleases(
			githubConstant.DelveNamespace,
			githubConstant.DelveRepository,
		),
		v,
	); r != nil {
		d = project.ReplaceDelveVersion(d, semverTrim.Trim(r.Name))
	}

	system.SaveFile(filepath.Join(directory, file), d)
}

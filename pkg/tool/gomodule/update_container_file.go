package gomodule

import (
	"context"
	"github.com/coreos/go-semver/semver"
	"github.com/funtimecoding/soil/pkg/github"
	githubConstant "github.com/funtimecoding/soil/pkg/github/constant"
	"github.com/funtimecoding/soil/pkg/github/release"
	"github.com/funtimecoding/soil/pkg/project"
	"github.com/funtimecoding/soil/pkg/semantic_version"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func updateContainerFile(
	x context.Context,
	directory string,
	v *semver.Version,
	token string,
) {
	file := containerFileName(directory)

	if file == "" {
		return
	}

	d := project.RaiseGolangVersion(system.MustReadFile(directory, file), v)
	c := github.New(token)
	defer c.Close()

	if r := release.LatestCompatible(
		c.MustReleases(
			x,
			githubConstant.DelveNamespace,
			githubConstant.DelveRepository,
		),
		v,
	); r != nil {
		d = project.ReplaceDelveVersion(d, semantic_version.Trim(r.Name))
	}

	system.SaveFile(filepath.Join(directory, file), d)
}

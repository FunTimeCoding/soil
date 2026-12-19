package gobump

import (
	"context"
	"fmt"
	"github.com/coreos/go-semver/semver"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/git"
	gitConstant "github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/strings/join/key_value"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gobump/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobump/option"
)

func Run(
	x context.Context,
	o *option.Bump,
) error {
	d := o.Directory

	if r := system.FindDirectoryUp(
		d,
		gitConstant.Directory,
	); r != "" && system.ModuleRoot(d, r) != r {
		return fmt.Errorf(
			"%s is a nested module, its version line is not supported yet",
			system.ModuleRoot(d, r),
		)
	}

	if !git.IsCleanCommand(x, d) {
		s := git.Status(d)

		if !git.IsClean(s, false) {
			return fmt.Errorf("not clean:\n%s", s.String())
		}
	}

	git.Fetch(x, d)
	var next *semver.Version

	if versions := git.Versions(d); len(versions) == 0 {
		next = semver.New("0.0.0")
	} else {
		next = semver.New(versions[len(versions)-1].String())
	}

	switch o.Increase {
	case constant.Patch:
		next.BumpPatch()
	case constant.Minor:
		next.BumpMinor()
	case constant.Major:
		next.BumpMajor()
	default:
		return fmt.Errorf("unexpected increase: %s", o.Increase)
	}

	nextString := key_value.Empty(gitConstant.VersionPrefix, next.String())
	console.Format("Tag: %s\n", nextString)
	git.Tag(x, d, nextString)
	git.Push(x, d)

	return nil
}

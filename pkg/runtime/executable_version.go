package runtime

import (
	"context"
	"github.com/coreos/go-semver/semver"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/expression"
	"github.com/funtimecoding/soil/pkg/system"
)

func ExecutableVersion(x context.Context) *semver.Version {
	if m := expression.SubMatch(
		`go(\d+\.\d+\.\d+)`,
		system.Run(x, soil.Go, soil.Version),
	); m != "" {
		return semver.New(m)
	}

	return nil
}

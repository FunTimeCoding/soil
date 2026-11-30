package clean_job

import (
	"context"
	"fmt"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/console"
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	"github.com/funtimecoding/soil/pkg/gitlab/constant"
	"github.com/funtimecoding/soil/pkg/gitlab/face"
)

func Check(
	g face.GitLabClient,
	match string,
) error {
	x := context.Background()
	f := constant.Format.Copy().Tag(consoleConstant.TagDense)

	if match == "" {
		for _, r := range g.MustRunners(x, true) {
			console.Line(r.Format(f))
		}

		return fmt.Errorf(
			"--%s must match a runner description",
			argumentConstant.Match,
		)
	}

	r, found, e := g.FindRunnerByDescription(x, match)

	if e != nil {
		return e
	}

	if !found {
		return fmt.Errorf("no runner match")
	}

	RunnerWay(x, g, r, f)

	return nil
}

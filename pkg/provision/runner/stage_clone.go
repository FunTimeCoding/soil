package runner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"os"
)

func (r *Runner) stageClone(x context.Context) string {
	stage, e := os.MkdirTemp("", constant.RunnerStagePattern)
	errors.Panic(e)
	r.logger.Structured("stage_clone", constant.RunnerPath, stage)
	c := r.newRun().NoPanic()
	c.Start(x, "git", "clone", r.repository, stage)

	if c.Error != nil {
		r.removeStage(stage)
		errors.Panic(c.Error)
	}

	return stage
}

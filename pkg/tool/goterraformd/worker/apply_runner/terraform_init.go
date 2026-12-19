package apply_runner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/constant"
	"path/filepath"
)

func (r *Runner) terraformInit() {
	directory := filepath.Join(r.cloneDirectory, r.terraformDirectory)
	r.logger.Structured("terraform_init")
	c := r.newRun().NoPanic()
	c.Directory = directory
	c.Start(
		context.Background(),
		r.executable,
		constant.Init,
		constant.NotationArgument,
	)

	if c.Error != nil && r.needsUpgrade(c.OutputString) {
		r.logger.Structured("terraform_init_upgrade")
		u := r.newRun()
		u.Directory = directory
		u.Start(
			context.Background(),
			r.executable,
			constant.Init,
			constant.UpgradeArgument,
		)

		return
	}

	if c.Error != nil {
		panic(c.Error)
	}
}

package apply_runner

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/provision/model/run"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/external/terraform_plan"
	"path/filepath"
)

func (r *Runner) planApply(
	x context.Context,
	record *run.Run,
	target string,
) error {
	directory := filepath.Join(r.cloneDirectory, r.terraformDirectory)
	scratch := system.TemporaryDirectory(constant.PlanPattern)
	defer system.Remove(scratch)
	file := filepath.Join(scratch, constant.PlanFile)
	arguments := []string{
		r.executable,
		constant.PlanArgument,
		join.Equals([]string{constant.PlanFileFlag, file}),
		"-no-color",
	}

	if target != "" {
		arguments = append(arguments, fmt.Sprintf("-target=%s", target))
	}

	c := r.terraform(x, directory, arguments...)
	record.Output = c.OutputString
	record.ErrorOutput = c.ErrorString

	if c.Error != nil {
		return c.Error
	}

	s := r.terraform(
		x,
		directory,
		r.executable,
		constant.ShowArgument,
		constant.NotationArgument,
		file,
	)

	if s.Error != nil {
		record.ErrorOutput = s.ErrorString

		return s.Error
	}

	p, e := terraform_plan.Decode([]byte(s.OutputString))

	if e != nil {
		return e
	}

	a := r.terraform(
		x,
		directory,
		r.executable,
		constant.ApplyArgument,
		"-auto-approve",
		"-no-color",
		file,
	)
	record.Output = join.Empty(record.Output, a.OutputString)
	record.ErrorOutput = a.ErrorString

	if a.Error != nil {
		return a.Error
	}

	r.pending = terraform_plan.Downstream(p, constant.HostAttribute)

	return nil
}

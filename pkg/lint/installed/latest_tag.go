package installed

import (
	"context"
	gitConstant "github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/system/run"
	"strings"
)

func latestTag(x context.Context, directory string) string {
	r := run.New()
	r.Panic = false
	r.Directory = directory
	output := r.Start(
		x,
		gitConstant.Command,
		gitConstant.Describe,
		gitConstant.Tags,
		gitConstant.NoAbbreviation,
	)

	if r.Error != nil {
		return ""
	}

	return strings.TrimSpace(output)
}

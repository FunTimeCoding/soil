package git

import (
	"context"
	"github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/system/run"
	"strings"
)

func HooksPath(x context.Context, directory string) string {
	r := run.New()
	r.Panic = false
	r.Directory = directory
	r.Start(
		x,
		constant.Command,
		constant.Configuration,
		constant.Get,
		constant.HooksPathKey,
	)

	return strings.TrimSpace(r.OutputString)
}

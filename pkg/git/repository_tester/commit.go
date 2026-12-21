package repository_tester

import (
	"context"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/git/constant"
)

func (r *Tester) Commit(x context.Context, message string) {
	Command(x, r.Clone, "add", soil.CurrentDirectory)
	Command(x, r.Clone, constant.Commit, constant.MessageArgument, message)
}

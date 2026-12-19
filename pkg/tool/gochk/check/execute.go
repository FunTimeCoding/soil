package check

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/run"
	"strings"
)

func Execute(x context.Context, c []string) string {
	return strings.TrimSpace(run.New().Start(x, c...))
}

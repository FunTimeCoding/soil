package brave

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/brave/constant"
	"github.com/funtimecoding/soil/pkg/system/run"
)

func OpenProfile(
	x context.Context,
	settings string,
	profile string,
) {
	run.New().Launch(
		x,
		constant.BravePath,
		fmt.Sprintf("--user-data-dir=%s", settings),
		fmt.Sprintf("--profile-directory=%s", profile),
	)
}

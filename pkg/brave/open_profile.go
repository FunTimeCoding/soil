package brave

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/brave/constant"
	"github.com/funtimecoding/soil/pkg/system/run"
)

func OpenProfile(
	settings string,
	profile string,
) {
	run.New().Launch(
		constant.BravePath,
		fmt.Sprintf("--user-data-dir=%s", settings),
		fmt.Sprintf("--profile-directory=%s", profile),
	)
}

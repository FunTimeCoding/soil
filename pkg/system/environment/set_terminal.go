package environment

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/system/run"
)

func SetTerminal(
	x context.Context,
	k string,
	v string,
) {
	run.New().Start(
		x,
		"osascript",
		"-e",
		fmt.Sprintf(
			`tell application "iTerm2" to tell current session of current window to write text "export %s='%s'"`,
			k,
			v,
		),
	)
}

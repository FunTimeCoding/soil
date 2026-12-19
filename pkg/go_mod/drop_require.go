package go_mod

import (
	"context"
	"fmt"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/system"
)

func dropRequire(
	x context.Context,
	directory string,
	mod string,
) {
	system.RunDirectory(
		x,
		directory,
		soil.Go,
		soil.Mod,
		soil.Edit,
		fmt.Sprintf("-droprequire=%s", mod),
	)
}

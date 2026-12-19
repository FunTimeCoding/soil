package debian

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/constant"
)

func BuildPackage(x context.Context, root string) {
	console.Line(
		system.Run(
			x,
			constant.DpkgDeb,
			constant.DebianBuildArgument,
			constant.DebianRootOwnerGroup,
			root,
		),
	)
}

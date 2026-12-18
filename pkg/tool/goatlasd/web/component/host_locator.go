package component

import (
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
)

func HostLocator(
	kind string,
	name string,
) string {
	return join.Empty(
		constant.HostsPath,
		stringsConstant.Slash,
		segment(kind),
		stringsConstant.Slash,
		name,
	)
}

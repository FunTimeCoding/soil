package example

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/macos"
)

func Bundle() {
	macos.CreateBundle(
		system.WorkDirectory(),
		"Example",
		constant.Temporary,
		"tmp/example",
		"tmp/icon.icns",
		"com.example",
		soil.DefaultVersion,
	)
}

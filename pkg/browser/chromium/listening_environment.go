package chromium

import (
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/integers"
	"github.com/funtimecoding/soil/pkg/system/environment"
)

func ListeningEnvironment() bool {
	return Listening(
		environment.Required(constant.ChromiumHostEnvironment),
		integers.MustParse(
			environment.Required(constant.ChromiumPortEnvironment),
		),
	)
}

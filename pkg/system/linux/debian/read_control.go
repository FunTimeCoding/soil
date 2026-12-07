package debian

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system"
)

func ReadControl(path string) *Control {
	f := system.Open(path)
	defer errors.PanicClose(f)

	return parseControl(controlText(controlArchive(controlMember(f))))
}

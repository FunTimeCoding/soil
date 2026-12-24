package system

import (
	"archive/tar"
	"github.com/funtimecoding/soil/pkg/integers64"
	"os"
)

func HeaderFileMode(h *tar.Header) os.FileMode {
	return os.FileMode(integers64.MustUnsignedInteger32(h.Mode))
}

package scan

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/matrix"
	"io/fs"
)

func Frontends(
	v fs.FS,
	services []*Service,
) []*matrix.Frontend {
	var result []*matrix.Frontend

	for _, s := range services {
		if !s.Web {
			continue
		}

		f := scanFrontend(v, s)

		if f != nil {
			result = append(result, f)
		}
	}

	return result
}

package debian

import (
	"archive/tar"
	"bytes"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"io"
	"path"
)

func controlText(archive []byte) string {
	t := tar.NewReader(bytes.NewReader(archive))

	for {
		h, e := t.Next()

		if e == io.EOF {
			panic("control archive holds no control file")
		}

		errors.PanicOnError(e)

		if h.Typeflag == tar.TypeReg &&
			path.Base(h.Name) == constant.DebianControlFile {
			return string(system.ReadAll(t))
		}
	}
}

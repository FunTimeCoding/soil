package debian

import (
	"bytes"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/ulikunitz/xz"
	"path/filepath"
)

func controlArchive(
	name string,
	content []byte,
) []byte {
	r := bytes.NewReader(content)

	switch filepath.Ext(name) {
	case constant.DebianGnuZipExtension:
		z := system.GnuZipReader(r)
		defer errors.PanicClose(z)

		return system.ReadAll(z)
	case constant.DebianXzExtension:
		x, e := xz.NewReader(r)
		errors.PanicOnError(e)

		return system.ReadAll(x)
	}

	panic(fmt.Sprintf("unsupported control compression: %s", name))
}

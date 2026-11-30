package diff

import (
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"golang.org/x/mod/modfile"
)

func modulePathOnDisk(directory string) string {
	b, e := system.ReadBytes(directory, goModConstant.ModFile)

	if e != nil {
		return ""
	}

	return modfile.ModulePath(b)
}

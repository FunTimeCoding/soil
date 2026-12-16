package preposition_name

import (
	"golang.org/x/tools/go/packages"
	"strings"
)

func innerPath(p *packages.Package) string {
	if p.Module == nil {
		return p.PkgPath
	}

	return strings.TrimPrefix(strings.TrimPrefix(p.PkgPath, p.Module.Path), "/")
}

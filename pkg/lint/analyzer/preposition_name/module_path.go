package preposition_name

import "golang.org/x/tools/go/packages"

func modulePath(p *packages.Package) string {
	if p.Module == nil {
		return ""
	}

	return p.Module.Path
}

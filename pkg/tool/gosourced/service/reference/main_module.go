package reference

import "golang.org/x/tools/go/packages"

func mainModule(loaded []*packages.Package) string {
	for _, p := range loaded {
		if p.Module != nil && p.Module.Main {
			return p.Module.Path
		}
	}

	return ""
}

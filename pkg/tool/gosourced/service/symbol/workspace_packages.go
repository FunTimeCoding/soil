package symbol

import "golang.org/x/tools/go/packages"

func workspacePackages(all []*packages.Package) []*packages.Package {
	modules := workspaceModules(all)
	var result []*packages.Package
	packages.Visit(
		all,
		nil,
		func(p *packages.Package) {
			if p.Types != nil && inWorkspace(modules, p.PkgPath) {
				result = append(result, p)
			}
		},
	)

	return result
}

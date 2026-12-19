package constant

import "golang.org/x/tools/go/packages"

const DependencyMode = packages.NeedName |
	packages.NeedFiles |
	packages.NeedImports |
	packages.NeedDeps |
	packages.NeedModule

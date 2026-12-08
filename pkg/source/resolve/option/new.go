package option

import "golang.org/x/tools/go/packages"

func New(
	directory string,
	tags []string,
) *Load {
	return &Load{
		Directory: directory,
		Tags:      tags,
		Tests:     true,
		Mode:      packages.LoadSyntax | packages.NeedModule,
	}
}

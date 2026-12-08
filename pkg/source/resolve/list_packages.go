package resolve

import (
	"github.com/funtimecoding/soil/pkg/source/resolve/option"
	"golang.org/x/tools/go/packages"
)

func ListPackages(
	directory string,
	tags []string,
	patterns ...string,
) (map[string]bool, error) {
	o := option.New(directory, tags)
	o.Mode = packages.NeedName
	listed, _, e := Load(o, patterns...)

	if e != nil {
		return nil, e
	}

	return PackagePaths(listed), nil
}

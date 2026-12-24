package report

import (
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/lint/face"
	"github.com/funtimecoding/soil/pkg/source/build_tag"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/resolve"
	"github.com/funtimecoding/soil/pkg/source/resolve/option"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/vfs/warm_forest"
	"golang.org/x/tools/go/packages"
	"os"
)

func load(root string) ([]*packages.Package, *face.Set, []string, error) {
	o := option.New(root, build_tag.Discover(os.DirFS(root)))
	all, _, e := resolve.Load(o, goModConstant.AllPackages)

	if e != nil {
		return nil, nil, nil, e
	}

	result := resolve.PreferTestVariants(all)
	var failed []string

	for _, p := range result {
		if len(p.Errors) > 0 {
			failed = append(failed, p.PkgPath)
		}
	}

	faces := face.New(
		result,
		face.WithIndex(
			index.New(
				index.DefaultDirectory(system.Home()),
				warm_forest.New(),
				root,
				index.WithKinds(face.Kind()),
			),
		),
	)

	return result, faces, failed, nil
}

package scan

import (
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"go/ast"
	"io/fs"
	"path/filepath"
)

func closedClientOptionsConcern(
	v fs.FS,
	path string,
) *concern.Concern {
	f := parseWebFile(v, filepath.Join(path, "client", constant.NewFileName))

	if f == nil {
		return nil
	}

	for _, d := range f.Decls {
		n, okay := d.(*ast.FuncDecl)

		if !okay || n.Recv != nil || n.Name.Name != "New" {
			continue
		}

		if takesClientOptions(n.Type.Params.List) {
			return nil
		}

		return concern.NewPackage(
			constant.ClosedClientOptionsKey,
			constant.ClosedClientOptionsText,
			path,
		)
	}

	return nil
}

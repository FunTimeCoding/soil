package scan

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"go/ast"
	"io/fs"
	"path/filepath"
)

func (s *Service) checkRecordingMiddleware(
	v fs.FS,
	path string,
) {
	if !s.Generated || !s.Server {
		return
	}

	f := parseWebFile(
		v,
		filepath.Join(path, constant.ServerDirectory, constant.NewFileName),
	)

	if f == nil || !callsFunction(f, "", constant.StrictConstructor) {
		s.addConcern(
			constant.UnbuiltStrictServerKey,
			constant.UnbuiltStrictServerText,
			path,
		)

		return
	}

	names := recorderParameters(f)
	recorded := false
	ast.Inspect(
		f,
		func(n ast.Node) bool {
			c, okay := n.(*ast.CallExpr)

			if !okay || recorded {
				return !recorded
			}

			m, okay := c.Fun.(*ast.SelectorExpr)

			if okay && m.Sel.Name == constant.StrictConstructor &&
				len(c.Args) >= 2 && hasRecordingMiddleware(c.Args[1], names) {
				recorded = true
			}

			return true
		},
	)

	if !recorded {
		s.addConcern(
			constant.StrictMiddlewareKey,
			constant.StrictMiddlewareText,
			path,
		)
	}
}

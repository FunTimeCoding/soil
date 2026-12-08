package scan

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/vfs"
	"go/ast"
	"io/fs"
	"path/filepath"
)

func (s *Service) checkModelContext(
	v fs.FS,
	path string,
) {
	if !s.ModelContext {
		return
	}

	mc := filepath.Join(path, constant.ModelContextDirectory)

	if !vfs.Exists(v, filepath.Join(mc, constant.MountFileName)) {
		s.addConcern(constant.MissingMountKey, constant.MissingMountText, path)
	}

	if !vfs.Exists(v, filepath.Join(mc, constant.CaptureFile)) &&
		!vfs.Exists(v, filepath.Join(mc, constant.AnswerMessageFile)) {
		s.addConcern(
			constant.MissingCaptureFailKey,
			constant.MissingCaptureFailText,
			path,
		)
	}

	if vfs.Exists(v, filepath.Join(mc, "nested.go")) {
		s.addConcern(constant.StaleNestedKey, constant.StaleNestedText, path)
	}

	f := parseWebFile(v, filepath.Join(mc, constant.NewFileName))

	if f == nil {
		return
	}

	ast.Inspect(
		f,
		func(n ast.Node) bool {
			c, okay := n.(*ast.CallExpr)

			if !okay {
				return true
			}

			if m, okay := c.Fun.(*ast.SelectorExpr); okay &&
				m.Sel.Name == "NewMCPServer" {
				s.addConcern(
					constant.RawModelContextServerKey,
					constant.RawModelContextServerText,
					path,
				)

				return false
			}

			return true
		},
	)
}

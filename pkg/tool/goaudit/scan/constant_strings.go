package scan

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/parse"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/vfs"
	"go/ast"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
)

func constantStrings(v fs.FS) map[string]string {
	result := make(map[string]string)

	if !vfs.DirectoryExists(v, constant.ConstantDirectory) {
		return result
	}

	for _, name := range vfs.MustNames(v, constant.ConstantDirectory) {
		if !strings.HasSuffix(name, soil.GoExtension) {
			continue
		}

		file := filepath.Join(constant.ConstantDirectory, name)
		f, _, e := parse.Source(name, vfs.ReadString(v, file))

		if e != nil {
			continue
		}

		for _, d := range f.Decls {
			g, okay := d.(*ast.GenDecl)

			if !okay || g.Tok != token.CONST {
				continue
			}

			for _, s := range g.Specs {
				value, okay := s.(*ast.ValueSpec)

				if !okay {
					continue
				}

				for i, n := range value.Names {
					if i >= len(value.Values) {
						continue
					}

					if literal, okay := parse.StringValue(
						value.Values[i],
					); okay {
						result[n.Name] = literal
					}
				}
			}
		}
	}

	return result
}

package scan

import (
	"fmt"
	soil "github.com/funtimecoding/soil/pkg/constant"
	inventoryConstant "github.com/funtimecoding/soil/pkg/inventory/constant"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/parse"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/vfs"
	"go/ast"
	"io/fs"
	"path/filepath"
	"strings"
)

func RegisteredTools(
	v fs.FS,
	path string,
) ([]string, []*concern.Concern) {
	if !vfs.DirectoryExists(v, constant.ModelContextDirectory) {
		return nil, []*concern.Concern{
			concern.NewPackage(
				constant.MappedServiceMissingKey,
				constant.MappedServiceMissingText,
				path,
			),
		}
	}

	constants := constantStrings(v)
	var names []string
	var concerns []*concern.Concern
	prefix := fmt.Sprintf("%s/", constant.ModelContextDirectory)

	for _, file := range vfs.Files(v) {
		if !strings.HasPrefix(file, prefix) ||
			!strings.HasSuffix(file, soil.GoExtension) {
			continue
		}

		f, _, e := parse.Source(filepath.Base(file), vfs.ReadString(v, file))

		if e != nil {
			concerns = append(
				concerns,
				concern.NewPackage(
					constant.FileNotParseableKey,
					constant.FileNotParseableText,
					filepath.Join(path, file),
				),
			)

			continue
		}

		if len(parse.FindCalls(f, "instance_tool", constant.NewFunction)) > 0 {
			names = append(
				names,
				inventoryConstant.ListInstances,
				inventoryConstant.UseInstance,
			)
		}

		for _, v := range constant.ProvisionTools {
			if len(parse.FindCalls(f, constant.ModelContextPackage, v[0])) > 0 {
				names = append(names, v[1])
			}
		}

		for _, c := range parse.FindCalls(f, "mcp", "NewTool") {
			if len(c.Args) == 0 {
				continue
			}

			if literal, okay := parse.StringValue(c.Args[0]); okay {
				names = append(names, literal)

				continue
			}

			if selector, okay := c.Args[0].(*ast.SelectorExpr); okay {
				if value, found := constants[selector.Sel.Name]; found {
					names = append(names, value)

					continue
				}
			}

			concerns = append(
				concerns,
				concern.NewPackage(
					constant.UnresolvedToolNameKey,
					constant.UnresolvedToolNameText,
					filepath.Join(path, file),
				),
			)
		}
	}

	return names, concerns
}

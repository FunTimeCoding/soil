package file

import (
	"fmt"
	"github.com/dave/dst/decorator"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/output"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/syntax_decoration"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/change_sink"
	"go/parser"
	"go/token"
	"path/filepath"
)

func addImportBody(
	directory string,
	filePath string,
	importPath string,
	alias string,
	out *change_sink.Sink,
) (*output.Results, error) {
	r := output.NewResults(directory)
	fullPath := filePath

	if !filepath.IsAbs(fullPath) {
		fullPath = filepath.Join(directory, filePath)
	}

	fileSet := token.NewFileSet()
	file, e := decorator.ParseFile(fileSet, fullPath, nil, parser.ParseComments)

	if e != nil {
		return nil, e
	}

	syntax_decoration.AddImport(file, importPath, alias)
	e = syntax_decoration.WriteFile(file, fullPath, out)

	if e != nil {
		return nil, e
	}

	message := fmt.Sprintf("added %s", importPath)

	if alias != "" {
		message = fmt.Sprintf("added %s as %s", importPath, alias)
	}

	r.AddConcern(concern.NewFile("import", message, filePath, true))

	return r, nil
}

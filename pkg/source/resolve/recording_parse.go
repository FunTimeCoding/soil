package resolve

import (
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"go/ast"
	"go/parser"
	"go/token"
)

func recordingParse(s *load_source.Source) func(
	*token.FileSet,
	string,
	[]byte,
) (*ast.File, error) {
	if s == nil {
		return nil
	}

	return func(
		set *token.FileSet,
		filename string,
		o []byte,
	) (*ast.File, error) {
		f, e := parser.ParseFile(
			set,
			filename,
			o,
			parser.AllErrors|parser.ParseComments,
		)
		s.Record(filename, o, f)

		return f, e
	}
}

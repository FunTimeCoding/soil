package load_source

import (
	"go/ast"
	"go/parser"
	"go/token"
)

func (s *Source) Syntax(filename string) *ast.File {
	s.lock.Lock()
	f, found := s.syntax[filename]
	s.lock.Unlock()

	if found {
		return f
	}

	var result *ast.File

	if content, e := s.Read(filename); e == nil {
		if parsed, g := parser.ParseFile(
			token.NewFileSet(),
			filename,
			content,
			parser.ParseComments,
		); g == nil {
			result = parsed
		}
	}

	s.lock.Lock()
	s.syntax[filename] = result
	s.lock.Unlock()

	return result
}

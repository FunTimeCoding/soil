package load_source

import "go/ast"

func (s *Source) Generated(filename string) bool {
	f := s.Syntax(filename)

	return f != nil && ast.IsGenerated(f)
}

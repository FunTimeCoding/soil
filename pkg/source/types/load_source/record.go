package load_source

import "go/ast"

func (s *Source) Record(
	filename string,
	o []byte,
	file *ast.File,
) {
	s.lock.Lock()
	defer s.lock.Unlock()
	s.parsed[filename] = o

	if file != nil {
		s.syntax[filename] = file
	}
}

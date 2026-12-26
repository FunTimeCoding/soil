package change_sink

import (
	"github.com/funtimecoding/soil/pkg/lint/types/symbol_move"
	"github.com/funtimecoding/soil/pkg/system"
)

func (s *Sink) Resymbol(
	directory string,
	name string,
	newDirectory string,
	newName string,
) {
	if !system.Encloses(s.root, directory) ||
		!system.Encloses(s.root, newDirectory) {
		return
	}

	s.symbols = append(
		s.symbols,
		symbol_move.New(directory, name, newDirectory, newName),
	)
}

package index

import (
	"crypto/sha256"
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
)

func (s *Snapshot) parsedHash(
	read *load_source.Source,
	files []string,
) string {
	return hashFiles(
		files,
		func(path string) ([32]byte, bool) {
			if content, parsed := read.Parsed(path); parsed {
				return sha256.Sum256(content), true
			}

			return s.sumOf(path)
		},
	)
}

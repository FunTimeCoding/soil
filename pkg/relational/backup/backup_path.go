package backup

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"path/filepath"
)

func (s *Store) backupPath(
	instance string,
	name string,
) string {
	return filepath.Join(
		s.instanceDirectory(instance),
		join.Empty(name, s.extension),
	)
}

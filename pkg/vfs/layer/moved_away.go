package layer

import "github.com/funtimecoding/soil/pkg/system"

func (l *Layer) movedAway(path string) bool {
	for _, c := range l.stack() {
		for directory := range c.directories {
			if system.InsideDirectory(directory, path) {
				return true
			}
		}
	}

	return false
}

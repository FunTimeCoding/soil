package layer

import "github.com/funtimecoding/soil/pkg/system"

func beneath(
	directory string,
	path string,
) bool {
	return path != directory && system.InsideDirectory(directory, path)
}

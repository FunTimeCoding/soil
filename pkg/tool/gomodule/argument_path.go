package gomodule

import "github.com/funtimecoding/soil/pkg/system"

func argumentPath(
	directory string,
	arguments []string,
) string {
	if len(arguments) == 0 {
		return directory
	}

	return system.ResolvePath(directory, arguments[0])
}

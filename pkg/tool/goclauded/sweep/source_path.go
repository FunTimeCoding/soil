package sweep

import "github.com/funtimecoding/soil/pkg/system"

func sourcePath(home string) string {
	return system.HomePath(home, ".claude", "projects")
}

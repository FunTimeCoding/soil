package control_socket

import "github.com/funtimecoding/soil/pkg/system"

func directory(home string) string {
	return system.HomePath(home, ".local", "share", "goprocessd")
}

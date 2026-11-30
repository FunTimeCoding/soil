package identity

import "github.com/funtimecoding/soil/pkg/system"

func (t *Tool) StorageDirectory(
	home string,
	create bool,
) string {
	return system.StorageDirectory(home, t.name, create)
}

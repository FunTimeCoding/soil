package system

import "github.com/funtimecoding/soil/pkg/system/constant"

func StorageDirectory(
	home string,
	name string,
	create bool,
) string {
	result := HomePath(home, constant.StoragePath, name)

	if create {
		MakeDirectory(result)
	}

	return result
}

package installed

import "path/filepath"

func CommandOwner(
	root string,
	name string,
) string {
	sources := modules(filepath.Dir(root))

	return owner(sources, name, commands(sources)[name])
}

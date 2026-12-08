package pointer

import (
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"path"
)

func PluginRoot(
	source string,
	exists func(string) bool,
) (string, bool) {
	for directory := path.Dir(source); ; directory = path.Dir(directory) {
		if exists(path.Join(directory, constant.PluginManifest)) {
			return directory, true
		}

		if directory == "." || directory == "/" {
			return "", false
		}
	}
}

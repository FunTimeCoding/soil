package module_cache

import "github.com/funtimecoding/soil/pkg/go_cache/constant"

func archive(suffix string) bool {
	return suffix == constant.ZipSuffix || suffix == constant.ZipHashSuffix
}

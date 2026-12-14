package module_cache

import (
	"github.com/funtimecoding/soil/pkg/go_cache/constant"
	"strings"
)

func versionSuffix(name string) (string, string, bool) {
	for _, s := range []string{
		constant.MetadataSuffix,
		constant.ModSuffix,
		constant.ZipSuffix,
		constant.ZipHashSuffix,
		constant.LockSuffix,
		constant.PartialSuffix,
	} {
		if v, okay := strings.CutSuffix(name, s); okay {
			return v, s, true
		}
	}

	return "", "", false
}

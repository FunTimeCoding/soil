package module_cache

import (
	"github.com/funtimecoding/soil/pkg/go_cache/constant"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"os"
	"strings"
)

func readSum(
	path string,
	code map[string]bool,
	modules map[string]bool,
) error {
	b, e := os.ReadFile(path)

	if e != nil {
		return e
	}

	for line := range strings.SplitSeq(string(b), stringsConstant.Unix) {
		f := strings.Fields(line)

		if len(f) < 2 {
			continue
		}

		target := code
		version, sumOnly := strings.CutSuffix(f[1], constant.ModuleSumSuffix)

		if sumOnly {
			target = modules
		}

		if k, okay := key(f[0], version); okay {
			target[k] = true
		}
	}

	return nil
}

package module_tester

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/go_cache/constant"
	"runtime"
)

func (t *Tester) Toolchain(version string) string {
	return fmt.Sprintf(
		"%s@%s",
		constant.ToolchainPath,
		fmt.Sprintf(
			constant.ToolchainVersionForm,
			version,
			runtime.GOOS,
			runtime.GOARCH,
		),
	)
}

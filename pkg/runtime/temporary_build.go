package runtime

import (
	"os"
	"strings"
)

func TemporaryBuild() bool {
	return strings.Contains(os.Args[0], "go-build")
}

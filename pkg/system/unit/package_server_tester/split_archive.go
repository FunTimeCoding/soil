package package_server_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"os"
)

func SplitArchive(apkPath string) [][]byte {
	result, e := os.ReadFile(apkPath)
	errors.Panic(e)

	return SplitArchiveBytes(result)
}

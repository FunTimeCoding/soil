package go_mod

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/go_mod/constant"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
	"strings"
)

func cleanSum(
	directory string,
	mod string,
	version string,
) {
	path := filepath.Join(directory, constant.SumFile)

	if !system.FileExists(path) {
		return
	}

	content := system.MustReadFile(directory, constant.SumFile)
	prefix := fmt.Sprintf("%s %s", mod, version)
	var lines []string

	for line := range strings.SplitSeq(content, stringsConstant.Unix) {
		if !strings.HasPrefix(line, prefix) {
			lines = append(lines, line)
		}
	}

	system.SaveFile(path, join.NewLine(lines))
}

package gobreak

import (
	"fmt"
	gitConstant "github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gobreak/break_file"
	"github.com/funtimecoding/soil/pkg/tool/gobreak/break_result"
	"github.com/funtimecoding/soil/pkg/tool/gobreak/constant"
	"path/filepath"
)

func Run(file string) ([]*break_result.Result, int, error) {
	root := system.FindDirectoryUp(filepath.Dir(file), gitConstant.Directory)

	if root == "" {
		return nil, 0, fmt.Errorf(constant.NoRepository, file)
	}

	directory := system.TemporaryDirectory(constant.TemporaryPrefix)
	defer system.Remove(directory)

	return runBreaks(root, break_file.Load(file), directory)
}

package scan

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"go/ast"
	"io/fs"
	"path/filepath"
)

func (s *Service) checkDaemonRecorder(
	v fs.FS,
	path string,
) {
	directory := filepath.Join(path, constant.DaemonDirectory)
	f := parseWebFile(v, filepath.Join(directory, constant.NewFileName))

	if f == nil {
		return
	}

	names := recorderParameters(f)

	if len(names) == 0 {
		return
	}

	var files []*ast.File

	for _, name := range sourceFiles(v, directory) {
		if g := parseWebFile(v, name); g != nil {
			files = append(files, g)
		}
	}

	for _, surface := range constant.Surfaces {
		g := parseWebFile(v, filepath.Join(path, surface, constant.NewFileName))

		if g == nil || len(recorderParameters(g)) == 0 ||
			handsRecorder(files, surface, names) {
			continue
		}

		s.addConcern(
			constant.DroppedRecorderKey,
			fmt.Sprintf(constant.DroppedRecorderText, surface),
			path,
		)
	}
}

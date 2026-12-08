package scan

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"path/filepath"
	"sort"
)

func MissingSentry(v fs.FS) []*concern.Concern {
	programs := make(map[string]bool)

	if !vfs.DirectoryExists(v, "cmd") {
		return nil
	}

	for _, name := range vfs.MustNames(v, "cmd") {
		if name == "example" {
			continue
		}

		if !vfs.DirectoryExists(v, filepath.Join("cmd", name)) {
			continue
		}

		programs[name] = false
	}

	for name := range programs {
		if hasSentryReporter(v, filepath.Join("cmd", name)) {
			programs[name] = true
		}
	}

	var result []*concern.Concern

	for name, hasSentry := range programs {
		if !hasSentry {
			result = append(
				result,
				concern.NewPackage(
					constant.MissingSentryKey,
					constant.MissingSentryText,
					fmt.Sprintf("cmd/%s", name),
				),
			)
		}
	}

	sort.Slice(
		result,
		func(i, j int) bool {
			return result[i].Path < result[j].Path
		},
	)

	return result
}

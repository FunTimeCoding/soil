package scan

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
)

func IdentityWarnings(
	v fs.FS,
	services []*Service,
) []*concern.Concern {
	checked := map[string]bool{}

	for _, s := range services {
		checked[s.Name] = true
	}

	var result []*concern.Concern
	toolDirectory := "pkg/tool"

	if !vfs.DirectoryExists(v, toolDirectory) {
		return nil
	}

	for _, name := range vfs.MustNames(v, toolDirectory) {
		if !strings.HasPrefix(name, soil.Go) {
			continue
		}

		if checked[name] {
			continue
		}

		path := filepath.Join(toolDirectory, name)

		if !vfs.DirectoryExists(v, filepath.Join(path, constant.ConstantDirectory)) {
			continue
		}

		result = append(result, IdentityConcerns(v, path, name)...)
	}

	sort.Slice(
		result,
		func(i, j int) bool {
			return result[i].Path < result[j].Path
		},
	)

	return result
}

package transcript

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/claude/permission/allowlist/setting"
	"io/fs"
)

func projectDirectories(
	cache map[string][]string,
	home string,
	project string,
) ([]string, error) {
	if directories, okay := cache[project]; okay {
		return directories, nil
	}

	var directories []string

	for _, path := range settingsPaths(home, project) {
		f, e := setting.Read(path)

		if errors.Is(e, fs.ErrNotExist) {
			continue
		}

		if e != nil {
			return nil, e
		}

		if f.Permissions != nil {
			directories = append(
				directories,
				f.Permissions.AdditionalDirectories...,
			)
		}
	}

	cache[project] = directories

	return directories, nil
}

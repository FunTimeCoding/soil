package goreplace

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goreplace/constant"
	"github.com/funtimecoding/soil/pkg/tool/goreplace/file_edit"
	"strings"
)

func split(input string) ([]*file_edit.Edit, error) {
	var result []*file_edit.Edit
	var current []string
	named := map[string]bool{}
	flush := func() {
		if len(result) > 0 {
			result[len(result)-1].Input = strings.Join(current, "\n")
		}
	}

	for i, line := range strings.Split(input, "\n") {
		if path, okay := strings.CutPrefix(line, constant.FileMarker); okay {
			path = strings.TrimSpace(path)

			if path == "" {
				return nil, fmt.Errorf(constant.FileUnnamed, i+1)
			}

			if named[path] {
				return nil, fmt.Errorf(constant.FileTwice, i+1, path)
			}

			flush()
			named[path] = true
			result = append(result, file_edit.New(path, ""))
			current = nil

			continue
		}

		if len(result) == 0 {
			if strings.TrimSpace(line) != "" {
				return nil, fmt.Errorf(constant.FileFirst, i+1)
			}

			continue
		}

		current = append(current, line)
	}

	flush()

	if len(result) == 0 {
		return nil, fmt.Errorf(constant.NoFiles)
	}

	return result, nil
}

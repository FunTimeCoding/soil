package inspection_export

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/source"
	"io/fs"
	"os"
	"path/filepath"
)

func category(
	root string,
	path string,
	inspection string,
	declined map[string]string,
	generated map[string]bool,
) (string, error) {
	known, seen := generated[path]

	if !seen {
		b, e := os.ReadFile(filepath.Join(root, path))

		if errors.Is(e, fs.ErrNotExist) {
			return constant.CategoryGone, nil
		}

		if e != nil {
			return "", e
		}

		known = source.IsGeneratedHeader(string(b))
		generated[path] = known
	}

	if known {
		return constant.CategoryGenerated, nil
	}

	if _, okay := declined[inspection]; okay {
		return constant.CategoryDeclined, nil
	}

	return constant.CategoryOpen, nil
}

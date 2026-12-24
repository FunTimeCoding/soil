package inspection_export

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/lint/inspection_export/inspection_configuration"
	"github.com/funtimecoding/soil/pkg/markup"
	"io/fs"
	"os"
	"path/filepath"
)

func declined(root string) (map[string]string, error) {
	b, e := os.ReadFile(filepath.Join(root, constant.InspectionConfiguration))

	if errors.Is(e, fs.ErrNotExist) {
		return map[string]string{}, nil
	}

	if e != nil {
		return nil, e
	}

	var result inspection_configuration.Configuration

	if f := markup.Decode(string(b), &result); f != nil {
		return nil, f
	}

	if result.Declined == nil {
		return map[string]string{}, nil
	}

	return result.Declined, nil
}

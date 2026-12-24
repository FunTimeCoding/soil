package unreached_function

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/lint/unreached_function/unreached_configuration"
	"github.com/funtimecoding/soil/pkg/markup"
	"io/fs"
	"os"
	"path/filepath"
)

func keepList(root string) (map[string]string, error) {
	b, e := os.ReadFile(filepath.Join(root, constant.UnreachedConfiguration))

	if errors.Is(e, fs.ErrNotExist) {
		return map[string]string{}, nil
	}

	if e != nil {
		return nil, e
	}

	var result unreached_configuration.Configuration

	if f := markup.Decode(string(b), &result); f != nil {
		return nil, f
	}

	if result.Keep == nil {
		return map[string]string{}, nil
	}

	return result.Keep, nil
}

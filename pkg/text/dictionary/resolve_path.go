package dictionary

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/system"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/text/constant"
	"path/filepath"
)

func ResolvePath(directory string) (string, error) {
	candidates := []string{
		filepath.Join(directory, constant.DictionaryFile),
		filepath.Join(
			directory,
			systemConstant.DocumentPath,
			constant.DictionaryFile,
		),
	}
	result := system.FirstFile(candidates...)

	if result == "" {
		return "", fmt.Errorf("dictionary not found: %v", candidates)
	}

	return result, nil
}

package gorenovate

import (
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gorenovate/constant"
	"path/filepath"
)

func parseConfiguration(directory string) *Configuration {
	path := filepath.Join(directory, constant.RenovateFile)

	if !system.FileExists(path) {
		return nil
	}

	var result Configuration
	notation.MustDecodeBytes(system.ReadBytesUnsafe(path), &result, false)

	return &result
}

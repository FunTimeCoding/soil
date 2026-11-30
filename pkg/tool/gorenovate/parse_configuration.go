package gorenovate

import (
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gorenovate/constant"
	"path/filepath"
)

func parseConfiguration(directory string) *Configuration {
	if !system.FileExists(filepath.Join(directory, constant.RenovateFile)) {
		return nil
	}

	var result Configuration
	notation.MustDecodeBytes(
		system.MustReadBytes(directory, constant.RenovateFile),
		&result,
		false,
	)

	return &result
}

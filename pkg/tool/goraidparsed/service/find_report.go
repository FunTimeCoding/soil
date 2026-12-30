package service

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
	"strings"
)

func findReport(workdir string) string {
	for _, entry := range system.ReadDirectory(workdir) {
		if strings.HasSuffix(entry.Name(), soil.HypertextExtension) {
			return filepath.Join(workdir, entry.Name())
		}
	}

	return ""
}

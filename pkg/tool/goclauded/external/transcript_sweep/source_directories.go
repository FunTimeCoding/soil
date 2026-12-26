package transcript_sweep

import (
	"os"
	"path/filepath"
)

func SourceDirectories(home string) []string {
	base := sourcePath(home)
	entries, e := os.ReadDir(base)

	if e != nil {
		return nil
	}

	var result []string

	for _, entry := range entries {
		if entry.IsDir() {
			result = append(result, filepath.Join(base, entry.Name()))
		}
	}

	return result
}

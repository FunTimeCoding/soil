package resolve

import (
	"os"
	"time"
)

func newest(directory string) time.Time {
	var result time.Time

	if directory == "" {
		return result
	}

	entries, e := os.ReadDir(directory)

	if e != nil {
		return result
	}

	for _, entry := range entries {
		if i, f := entry.Info(); f == nil && i.ModTime().After(result) {
			result = i.ModTime()
		}
	}

	return result
}

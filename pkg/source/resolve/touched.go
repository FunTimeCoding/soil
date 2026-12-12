package resolve

import (
	"golang.org/x/tools/go/packages"
	"os"
	"time"
)

func touched(p *packages.Package) time.Time {
	var result time.Time
	directory := packageDirectory(p)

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

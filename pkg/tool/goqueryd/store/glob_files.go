package store

import (
	"github.com/bmatcuk/doublestar/v4"
	"os"
)

func globFiles(
	root string,
	pattern string,
) ([]string, error) {
	var result []string
	base := os.DirFS(root)
	matches, e := doublestar.Glob(base, pattern)

	if e != nil {
		return nil, e
	}

	for _, match := range matches {
		if isHidden(match) {
			continue
		}

		result = append(result, match)
	}

	return result, nil
}

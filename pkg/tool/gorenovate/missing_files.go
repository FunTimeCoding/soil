package gorenovate

import (
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
)

func missingFiles(
	directory string,
	c *Configuration,
) []string {
	var result []string

	for _, r := range c.PackageRules {
		for _, f := range r.MatchFiles {
			if !system.FileExists(filepath.Join(directory, f)) {
				result = append(result, f)
			}
		}
	}

	return result
}

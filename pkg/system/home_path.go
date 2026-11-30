package system

import (
	"fmt"
	"path/filepath"
)

func HomePath(
	home string,
	parts ...string,
) string {
	if !filepath.IsAbs(home) {
		panic(fmt.Sprintf("home directory is not absolute: %q", home))
	}

	return filepath.Join(append([]string{home}, parts...)...)
}

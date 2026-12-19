package go_mod

import (
	"context"
	"strings"
)

func UpdateDirectDependencies(
	x context.Context,
	directory string,
	exclusiveMatches []string,
	continueOnError bool,
) {
	hasExclusive := len(exclusiveMatches) > 0

	for _, d := range ReadDirectory(directory).Require {
		if d.Indirect {
			continue
		}

		if hasExclusive {
			var found bool

			for _, m := range exclusiveMatches {
				if strings.Contains(d.Mod.Path, m) {
					found = true

					break
				}
			}

			if !found {
				continue
			}
		}

		Update(x, directory, d.Mod.Path, hasExclusive, continueOnError)
	}
}

package installed

import (
	"context"
	"golang.org/x/mod/semver"
	"path/filepath"
)

func Outdated(x context.Context, root string) []*Binary {
	sources := modules(filepath.Dir(root))
	names := commands(sources)
	known := make(map[string]bool, len(names))

	for n := range names {
		known[n] = true
	}

	latest := make(map[string]string)
	var result []*Binary

	for _, b := range PathBinaries(known) {
		if meant := owner(sources, b.Name, names[b.Name]); meant != "" &&
			meant != b.Module {
			b.Meant = meant
			b.Directory = sources[meant]
			result = append(result, b)

			continue
		}

		module := b.Module

		if _, okay := sources[module]; !okay {
			candidates := names[b.Name]

			if len(candidates) != 1 {
				continue
			}

			module = candidates[0]
		}

		b.Directory = sources[module]

		if !semver.IsValid(b.Version) {
			result = append(result, b)

			continue
		}

		if _, okay := latest[b.Directory]; !okay {
			latest[b.Directory] = latestTag(x, b.Directory)
		}

		if Stale(b.Version, latest[b.Directory]) {
			result = append(result, b)
		}
	}

	return result
}

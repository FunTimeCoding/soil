package layer

import (
	"maps"
	"slices"
)

func (l *Layer) effectiveRenames() map[string]string {
	targets := map[string]bool{}

	for _, c := range l.stack() {
		for path := range c.renamed {
			targets[path] = true
		}
	}

	result := map[string]string{}

	for _, path := range slices.Sorted(maps.Keys(targets)) {
		if _, _, _, source, at := l.lookup(path); at != nil {
			result[path] = source
		}
	}

	return result
}

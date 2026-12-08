package layer

import (
	"github.com/funtimecoding/soil/pkg/system"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

func (l *Layer) Commit(guards ...Guard) ([]string, error) {
	touched := l.touched()

	if len(touched) == 0 {
		return nil, nil
	}

	if l.beforeCommit != nil {
		l.beforeCommit()
	}

	changed := l.changed(touched)
	refused := l.touchedChanges(touched, changed)

	for _, g := range guards {
		refused = append(refused, g(touched, changed)...)
	}

	refused = append(refused, l.stale()...)

	if len(refused) > 0 {
		return slices.Compact(slices.Sorted(slices.Values(refused))), nil
	}

	renames := l.effectiveRenames()

	for _, target := range slices.Sorted(maps.Keys(renames)) {
		if f := renameFile(renames[target], target); f != nil {
			return nil, f
		}
	}

	for _, path := range touched {
		content, written, _, _, _ := l.lookup(path)

		if !written {
			continue
		}

		system.EnsurePathExists(filepath.Dir(path))

		if f := writeFile(path, content); f != nil {
			return nil, f
		}
	}

	for _, path := range touched {
		if _, _, removed, _, _ := l.lookup(path); !removed || !system.FileExists(path) {
			continue
		}

		if f := os.Remove(path); f != nil {
			return nil, f
		}
	}

	for _, c := range l.stack() {
		for directory := range c.directories {
			if f := removeEmpty(directory); f != nil {
				return nil, f
			}
		}
	}

	return nil, nil
}

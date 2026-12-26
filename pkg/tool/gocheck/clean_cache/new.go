package clean_cache

import (
	"github.com/funtimecoding/soil/pkg/lint/face"
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
	"slices"
)

func New(
	snapshot *index.Snapshot,
	s *load_source.Source,
	comment bool,
	ours []string,
) *Cache {
	return &Cache{
		snapshot:  snapshot,
		source:    s,
		faces:     face.New(nil, face.WithWorkspace(snapshot)).Fingerprint(),
		comment:   comment,
		ours:      slices.Sorted(slices.Values(ours)),
		listed:    make(map[string][]string),
		constants: make(map[string]string),
	}
}

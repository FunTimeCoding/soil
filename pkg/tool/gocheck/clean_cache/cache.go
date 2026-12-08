package clean_cache

import (
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/source/types/load_source"
)

type Cache struct {
	snapshot  *index.Snapshot
	source    *load_source.Source
	faces     string
	comment   bool
	ours      []string
	listed    map[string][]string
	constants map[string]string
}

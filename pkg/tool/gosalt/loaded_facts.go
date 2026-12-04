package gosalt

import (
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/salt/types/facts"
	"github.com/funtimecoding/soil/pkg/system"
)

func loadedFacts(
	work string,
	paths []string,
) []*facts.Facts {
	var result []*facts.Facts

	for _, p := range resolved(work, paths) {
		f := facts.New()
		notation.MustDecode(system.MustReadFileUnsafe(p), f, false)
		result = append(result, f)
	}

	return result
}

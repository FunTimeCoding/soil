package mutation_report

import (
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/system"
)

func Load(path string) *Report {
	var result Report
	notation.MustDecodeBytes(system.MustReadBytesUnsafe(path), &result, false)

	return &result
}

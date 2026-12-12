package resolve

import (
	"golang.org/x/tools/go/packages"
	"path/filepath"
	"slices"
)

func packageDirectory(p *packages.Package) string {
	if p.Dir != "" {
		return p.Dir
	}

	files := slices.Concat(
		p.GoFiles,
		p.CompiledGoFiles,
		p.OtherFiles,
		p.IgnoredFiles,
	)

	if len(files) == 0 {
		return ""
	}

	return filepath.Dir(files[0])
}

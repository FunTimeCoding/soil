package resolve

import (
	"golang.org/x/tools/go/packages"
	"time"
)

func touched(p *packages.Package) time.Time {
	result := newest(packageDirectory(p))

	for _, d := range workspaceDependencies(p) {
		if t := newest(d); t.After(result) {
			result = t
		}
	}

	return result
}

package commit

import "golang.org/x/tools/go/packages"

func packageFailures(p *packages.Package) []packages.Error {
	var typed []packages.Error
	var listed []packages.Error

	for _, f := range p.Errors {
		if f.Kind == packages.ListError {
			listed = append(listed, f)
		} else {
			typed = append(typed, f)
		}
	}

	if len(typed) > 0 {
		return typed
	}

	return listed
}

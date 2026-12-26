package goreplace

import "io"

func RunFiles(
	input string,
	dryRun bool,
	out io.Writer,
) error {
	edits, e := split(input)

	if e != nil {
		return e
	}

	return applyEdits(edits, dryRun, out)
}

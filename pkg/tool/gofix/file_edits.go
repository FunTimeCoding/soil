package gofix

import (
	"go/token"
	"strings"
)

func fileEdits(
	fileSet *token.FileSet,
	edits []Edit,
	directory string,
) map[string][]FileEdit {
	result := make(map[string][]FileEdit)

	for _, e := range edits {
		position := fileSet.Position(e.position)
		endPosition := fileSet.Position(e.end)
		path := position.Filename

		if !strings.HasPrefix(path, directory) {
			continue
		}

		result[path] = append(
			result[path],
			FileEdit{
				offset:  position.Offset,
				length:  endPosition.Offset - position.Offset,
				newText: e.newText,
			},
		)
	}

	return result
}

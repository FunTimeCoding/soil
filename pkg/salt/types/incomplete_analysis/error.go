package incomplete_analysis

import (
	"fmt"
	"strings"
)

func (e *IncompleteAnalysisError) Error() string {
	var parts []string

	for _, f := range e.Failures {
		parts = append(parts, fmt.Sprintf("%s (%s)", f.State, f.Error))
	}

	if e.Tree != "" {
		return fmt.Sprintf(
			"analysis incomplete, reached files do not parse in the tree %s the change: %s",
			e.Tree,
			strings.Join(parts, "; "),
		)
	}

	return fmt.Sprintf(
		"analysis incomplete, reached files do not parse: %s",
		strings.Join(parts, "; "),
	)
}

package scan

import (
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
	"maps"
	"slices"
	"strconv"
)

func statusCapture(code string) (
	captured bool,
	uncaptured bool,
) {
	for _, a := range append(
		slices.Collect(maps.Values(errorsConstant.Answers)),
		errorsConstant.UnclassifiedAnswer,
	) {
		if strconv.Itoa(a.Status) != code {
			continue
		}

		if a.Captured {
			captured = true
		} else {
			uncaptured = true
		}
	}

	return captured, uncaptured
}

package store

import (
	"fmt"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/strings/split"
	"slices"
	"strings"
)

func sourceTypePrefixes(p string) []string {
	parts := split.Slash(strings.Trim(p, stringsConstant.Slash))
	result := make([]string, 0, len(parts))

	for i := range slices.Backward(parts) {
		result = append(result, fmt.Sprintf("%s/", join.Slash(parts[:i+1])))
	}

	result = append(result, "")

	return result
}

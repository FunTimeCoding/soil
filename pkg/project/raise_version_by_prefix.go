package project

import (
	"fmt"
	"github.com/coreos/go-semver/semver"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"regexp"
	"strings"
)

func RaiseVersionByPrefix(
	content string,
	v *semver.Version,
	prefix string,
) string {
	r := regexp.MustCompile(fmt.Sprintf(`(%s)([0-9]+\.[0-9]+\.[0-9]+)`, prefix))

	return r.ReplaceAllStringFunc(
		content,
		func(match string) string {
			parts := r.FindStringSubmatch(match)
			current := parts[len(parts)-1]

			if !semver.New(current).LessThan(*v) {
				return match
			}

			return join.Empty(strings.TrimSuffix(match, current), v.String())
		},
	)
}

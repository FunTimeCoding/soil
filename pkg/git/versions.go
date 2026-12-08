package git

import (
	"github.com/coreos/go-semver/semver"
	"github.com/funtimecoding/soil/pkg/git/constant"
	"strings"
)

func Versions(path string) semver.Versions {
	var result semver.Versions

	for _, t := range Tags(path) {
		if after, okay := strings.CutPrefix(t, constant.VersionPrefix); okay {
			result = append(result, semver.New(after))
		}
	}

	semver.Sort(result)

	return result
}

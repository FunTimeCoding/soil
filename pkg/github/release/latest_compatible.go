package release

import (
	"github.com/coreos/go-semver/semver"
	"github.com/funtimecoding/soil/pkg/semantic_version"
)

func LatestCompatible(
	v []*Release,
	other *semver.Version,
) *Release {
	for _, e := range v {
		s := semver.New(semantic_version.Trim(e.Name))

		if s.Major == other.Major && s.Minor == other.Minor {
			return e
		}
	}

	return nil
}

package packages

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"gitlab.com/gitlab-org/api/client-go/v3"
	"log"
)

func FindVersion(
	v []*gitlab.Package,
	version string,
) *gitlab.Package {
	if version == "" {
		log.Panicf("empty version")
	}

	errors.PanicInvalidSemanticVersion(version)

	if len(v) == 0 {
		return nil
	}

	for _, e := range v {
		errors.PanicInvalidSemanticVersion(e.Version)

		if e.Version == version {
			return e
		}
	}

	return nil
}

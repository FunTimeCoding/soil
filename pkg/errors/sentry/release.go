package sentry

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/constant"
)

func release(
	project string,
	version string,
) string {
	return fmt.Sprintf(constant.ReleaseFormat, project, version)
}

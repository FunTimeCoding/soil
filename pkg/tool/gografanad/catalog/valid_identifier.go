package catalog

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/constant"
)

func validIdentifier(identifier string) error {
	if !constant.IdentifierPattern.MatchString(identifier) {
		return fmt.Errorf(
			"dashboard file name not a grafana identifier: %s",
			identifier,
		)
	}

	return nil
}

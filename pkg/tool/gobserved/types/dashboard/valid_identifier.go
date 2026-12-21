package dashboard

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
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

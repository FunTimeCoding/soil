package sed

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gosed/sed/option"
)

func validate(o *option.Sed) error {
	if o.Host == "" {
		return fmt.Errorf("host required")
	}

	if o.Token == "" {
		return fmt.Errorf("token required")
	}

	if o.Owner == "" {
		return fmt.Errorf("owner required")
	}

	if o.Repository == "" {
		return fmt.Errorf("repository required")
	}

	if o.Branch == "" {
		return fmt.Errorf("branch required")
	}

	if o.Message == "" {
		return fmt.Errorf("message required")
	}

	hasPath := o.Path != ""
	hasActions := len(o.RawActions) > 0

	if hasPath && hasActions {
		return fmt.Errorf("cannot mix --path with --action")
	}

	if !hasPath && !hasActions {
		return fmt.Errorf(
			"either --path with --replace or --action is required",
		)
	}

	if hasPath && len(o.Replaces) == 0 {
		return fmt.Errorf("at least one replace required")
	}

	return nil
}

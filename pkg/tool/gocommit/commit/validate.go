package commit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gocommit/commit/option"
)

func validate(o *option.Commit) error {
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

	if o.Path == "" {
		return fmt.Errorf("path required")
	}

	if o.Template == "" {
		return fmt.Errorf("template required")
	}

	if o.Message == "" {
		return fmt.Errorf("message required")
	}

	return nil
}

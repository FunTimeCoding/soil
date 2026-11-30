package download

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/godownload/download/option"
)

func validate(o *option.Download) error {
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

	if o.PackageVersion == "" {
		return fmt.Errorf("package version required")
	}

	if o.Package == "" {
		return fmt.Errorf("package required")
	}

	return nil
}

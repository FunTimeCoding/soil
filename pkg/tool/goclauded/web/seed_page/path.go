package seed_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func Path(modified bool) string {
	if !modified {
		return constant.SeedsPath
	}

	return fmt.Sprintf(
		"%s?%s=%s",
		constant.SeedsPath,
		constant.SortParameter,
		constant.SortModified,
	)
}

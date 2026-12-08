package directory

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/directory/constant"
)

func GroupName(
	base string,
	name string,
) string {
	return fmt.Sprintf(
		"%s=%s,%s,%s",
		constant.NameAttribute,
		name,
		constant.GroupContainer,
		base,
	)
}

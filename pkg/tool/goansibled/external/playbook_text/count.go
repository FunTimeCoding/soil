package playbook_text

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
)

func count(
	name string,
	n int,
) string {
	return fmt.Sprintf(constant.ViewRecapCount, name, n)
}

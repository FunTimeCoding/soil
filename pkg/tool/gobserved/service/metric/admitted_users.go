package metric

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/reader"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/user"
)

func admittedUsers(
	readers []*reader.Reader,
	labels map[string]string,
) []*user.User {
	var result []*user.User

	for _, r := range readers {
		if r.Selector.Admits(labels) {
			result = appendUser(result, r.User)
		}
	}

	return result
}

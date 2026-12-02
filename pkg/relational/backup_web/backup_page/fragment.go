package backup_page

import (
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"net/url"
)

func fragment(
	path string,
	instance string,
) string {
	return join.Empty(
		path,
		"?",
		url.Values{constant.InstanceField: {instance}}.Encode(),
	)
}

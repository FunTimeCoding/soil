package fritz

import (
	"encoding/xml"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/fritz/response"
	"net/http"
)

func refusing(
	path string,
	action string,
) func(
	int,
	[]byte,
) error {
	return func(
		status int,
		body []byte,
	) error {
		var f response.Fault

		if xml.Unmarshal(body, &f) == nil && f.Code != "" {
			return unexpected.Format(
				"fritz %s %s: fault %s (%s)",
				path,
				action,
				f.Code,
				f.Description,
			)
		}

		return unexpected.Format(
			"fritz %s %s: %d %s",
			path,
			action,
			status,
			http.StatusText(status),
		)
	}
}

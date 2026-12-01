package band

import (
	"encoding/xml"
	"fmt"
	"github.com/funtimecoding/soil/pkg/band/response"
	"net/http"
)

func refusing(resource string) func(
	int,
	[]byte,
) error {
	return func(
		status int,
		body []byte,
	) error {
		var f response.Fault

		if xml.Unmarshal(body, &f) == nil && f.Text != "" {
			return faulted(resource, f)
		}

		return refused(
			resource,
			status,
			fmt.Sprintf("%d %s", status, http.StatusText(status)),
		)
	}
}

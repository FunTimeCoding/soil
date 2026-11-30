package gitlab

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"gitlab.com/gitlab-org/api/client-go/v3"
	"net/http"
)

func wrapMergeError(e error) error {
	f, okay := errors.AsType[*gitlab.ErrorResponse](e)

	if okay && (f.StatusCode == http.StatusMethodNotAllowed ||
		f.StatusCode == http.StatusNotAcceptable) {
		return conflict.Format(
			"merge refused, see detailed_merge_status: %s",
			f.Message,
		)
	}

	return wrapError(e)
}

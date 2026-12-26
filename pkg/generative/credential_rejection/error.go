package credential_rejection

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"net/http"
)

func (r *Rejection) Error() string {
	return fmt.Sprintf(
		constant.CredentialRejected,
		r.Endpoint,
		r.Status,
		http.StatusText(r.Status),
	)
}

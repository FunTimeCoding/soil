package gomcp

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/connection"
	"github.com/funtimecoding/soil/pkg/generative/credential_rejection"
	"github.com/funtimecoding/soil/pkg/tool/gomcp/constant"
	"net/http"
)

func outcome(
	server string,
	e error,
) string {
	if e == nil {
		return fmt.Sprintf(constant.AuthenticatedLine, server)
	}

	if r := credential_rejection.Find(e); r != nil {
		return fmt.Sprintf(
			constant.RejectedLine,
			server,
			r.Status,
			http.StatusText(r.Status),
		)
	}

	if f := connection.Classify(e); f != nil {
		return fmt.Sprintf(constant.UnreachableLine, server, f.Reason)
	}

	return fmt.Sprintf(constant.FailedLine, server, e)
}

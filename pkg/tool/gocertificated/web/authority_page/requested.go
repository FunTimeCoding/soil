package authority_page

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/authority_request"
	"slices"
)

func requested(r *authority_request.Request) string {
	return join.CommaSpace(
		slices.Concat(r.PermittedDomain, r.PermittedAddress, r.PermittedKind),
	)
}

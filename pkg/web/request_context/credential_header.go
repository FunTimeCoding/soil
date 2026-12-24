package request_context

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"slices"
)

func (c *Context) credentialHeader(name string) bool {
	canonical := http.CanonicalHeaderKey(name)
	matches := func(v string) bool {
		return http.CanonicalHeaderKey(v) == canonical
	}

	return slices.ContainsFunc(constant.CredentialHeaders, matches) ||
		slices.ContainsFunc(c.credential.Headers, matches)
}

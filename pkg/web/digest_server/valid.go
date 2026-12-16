package digest_server

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"strings"
)

func (s *Server) valid(q *http.Request) bool {
	header, okay := strings.CutPrefix(
		q.Header.Get(constant.AuthorizationHeader),
		constant.Digest,
	)

	if !okay {
		return false
	}

	f := fields(header)
	path := q.URL.RequestURI()

	return f[constant.DigestUser] == s.user &&
		f[constant.DigestRealm] == constant.DigestFixtureRealm &&
		f[constant.DigestNonce] == s.nonce &&
		f[constant.DigestOpaque] == constant.DigestFixtureOpaque &&
		f[constant.DigestLocation] == path &&
		f[constant.DigestResponse] == sum(
			sum(s.user, constant.DigestFixtureRealm, s.password),
			s.nonce,
			f[constant.DigestCount],
			f[constant.DigestClientNonce],
			constant.DigestProtection,
			sum(q.Method, path),
		)
}

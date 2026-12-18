package identity_tester

import (
	"crypto/sha256"
	"encoding/base64"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"io"
	"net/http"
	"strings"
)

func (o *Tester) Authorize(
	client string,
	redirect string,
	scope string,
	nonce string,
	verifier string,
) (int, string) {
	o.t.Helper()
	h := sha256.Sum256([]byte(verifier))
	r, e := o.requester.Exchange(
		o.t.Context(),
		request.Absolute(
			strings.Replace(
				o.Server.Issuer(),
				"/v2.0",
				"/oauth2/v2.0/authorize",
				1,
			),
		).
			WithParameter("client_id", client).
			WithParameter("response_type", "code").
			WithParameter("redirect_uri", redirect).
			WithParameter("scope", scope).
			WithParameter("state", "state-alfa").
			WithParameter("nonce", nonce).
			WithParameter(
				"code_challenge",
				base64.RawURLEncoding.EncodeToString(h[:]),
			).
			WithParameter("code_challenge_method", "S256").
			HaltRedirects(),
	)
	assert.FatalOnError(o.t, e)
	defer errors.PanicClose(r.Body)

	if r.StatusCode != http.StatusFound {
		b, f := io.ReadAll(r.Body)
		assert.FatalOnError(o.t, f)

		return r.StatusCode, string(b)
	}

	return r.StatusCode, r.Header.Get("Location")
}

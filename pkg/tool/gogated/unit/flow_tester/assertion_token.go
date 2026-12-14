package flow_tester

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/failure"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/google/uuid"
	"net/http"
	"net/url"
	"time"
)

func (o *Tester) AssertionToken(
	clientIdentifier string,
	named bool,
	audience string,
) (int, string) {
	o.t.Helper()
	key, e := rsa.GenerateKey(rand.Reader, 2048)
	assert.FatalOnError(o.t, e)
	signer, f := jose.NewSigner(
		jose.SigningKey{Algorithm: jose.RS256, Key: key},
		new(jose.SignerOptions).WithType("JWT"),
	)
	assert.FatalOnError(o.t, f)
	assertion, g := jwt.Signed(signer).Claims(
		jwt.Claims{
			Issuer:   clientIdentifier,
			Subject:  clientIdentifier,
			Audience: jwt.Audience{o.Issuer()},
			ID:       uuid.New().String(),
			Expiry:   jwt.NewNumericDate(time.Now().Add(time.Minute)),
		},
	).Serialize()
	assert.FatalOnError(o.t, g)
	form := url.Values{
		"grant_type": {constant.GrantClientCredentials},
		"client_assertion_type": {
			"urn:ietf:params:oauth:client-assertion-type:jwt-bearer",
		},
		"client_assertion": {assertion},
		"audience":         {audience},
	}

	if named {
		form.Set(webConstant.ClientIdentifierParameter, clientIdentifier)
	}

	r := o.Exchange(
		o.Target("/token").
			WithMethod(http.MethodPost).
			WithBody(webConstant.FormEncoded, []byte(form.Encode())),
	)
	defer errors.PanicClose(r.Body)
	var refusal failure.Failure
	assert.FatalOnError(o.t, json.NewDecoder(r.Body).Decode(&refusal))

	return r.StatusCode, refusal.Error
}

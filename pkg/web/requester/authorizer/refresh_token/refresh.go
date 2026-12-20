package refresh_token

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/face"
	"golang.org/x/oauth2"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func Refresh(
	x context.Context,
	c *http.Client,
	issuer string,
	locate func(context.Context) (string, error),
	client string,
	store face.TokenStore,
	audience string,
) (*oauth2.Token, error) {
	kept, found, e := store.FindToken(x)

	if e != nil {
		return nil, e
	}

	if !found {
		return nil, validation.New(constant.AuthenticationMissingFormat, issuer)
	}

	locator, e := locate(x)

	if e != nil {
		return nil, e
	}

	form := url.Values{
		constant.GrantTypeParameter:        {constant.RefreshGrant},
		constant.RefreshGrant:              {kept.RefreshToken},
		constant.ClientIdentifierParameter: {client},
	}

	if audience != "" {
		form.Set(constant.AudienceParameter, audience)
	}

	q, e := http.NewRequestWithContext(
		x,
		http.MethodPost,
		locator,
		strings.NewReader(form.Encode()),
	)

	if e != nil {
		return nil, e
	}

	q.Header.Set(constant.ContentTypeHeader, constant.FormEncoded)
	r, e := c.Do(q)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(r.Body)
	body, e := io.ReadAll(r.Body)

	if e != nil {
		return nil, e
	}

	if r.StatusCode != http.StatusOK {
		var refusal map[string]any

		if json.Unmarshal(body, &refusal) == nil &&
			refusal[constant.ErrorParameter] == constant.InvalidGrant {
			return nil, validation.New(
				constant.AuthenticationEndedFormat,
				issuer,
			)
		}

		return nil, unexpected.Format(constant.TokenRefusedFormat, r.Status)
	}

	var t oauth2.Token
	var extra map[string]any

	if f := json.NewDecoder(bytes.NewReader(body)).Decode(&t); f != nil {
		return nil, f
	}

	if f := json.Unmarshal(body, &extra); f != nil {
		return nil, f
	}

	t.Expiry = time.Now().Add(time.Duration(t.ExpiresIn) * time.Second)

	if t.RefreshToken != "" {
		if f := store.SaveToken(
			x,
			&oauth2.Token{RefreshToken: t.RefreshToken},
		); f != nil {
			return nil, f
		}
	}

	return t.WithExtra(extra), nil
}

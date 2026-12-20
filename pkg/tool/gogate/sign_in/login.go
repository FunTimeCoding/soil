package sign_in

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	gogatedConstant "github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/web"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/google/uuid"
	"golang.org/x/oauth2"
	"net"
	"net/http"
)

func (s *SignIn) Login(x context.Context) (string, error) {
	p, e := s.ensureProvider(x)

	if e != nil {
		return "", e
	}

	listener, e := net.Listen(
		"tcp",
		net.JoinHostPort(webConstant.Loopback, "0"),
	)

	if e != nil {
		return "", e
	}

	endpoint := p.Endpoint()
	endpoint.AuthStyle = oauth2.AuthStyleInParams
	c := &oauth2.Config{
		ClientID: s.client,
		Endpoint: endpoint,
		RedirectURL: fmt.Sprintf(
			"http://%s%s",
			listener.Addr().String(),
			webConstant.CallbackPath,
		),
		Scopes: []string{
			gogatedConstant.ScopeOpenIdentity,
			gogatedConstant.ScopeOffline,
			gogatedConstant.ScopeProfile,
			gogatedConstant.ScopeEmail,
		},
	}
	state := uuid.New().String()
	verifier := oauth2.GenerateVerifier()
	answers := make(chan callbackAnswer, 1)
	server := &http.Server{Handler: callback(state, answers)}
	web.ServeListenerAsynchronous(server, listener)
	defer errors.LogClose(server)
	s.open(c.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier)))
	waiting, cancel := context.WithTimeout(x, webConstant.LoginTimeout)
	defer cancel()
	var code string

	select {
	case a := <-answers:
		if a.failure != nil {
			return "", a.failure
		}

		code = a.code
	case <-waiting.Done():
		return "", waiting.Err()
	}

	t, e := c.Exchange(s.context(x), code, oauth2.VerifierOption(verifier))

	if e != nil {
		return "", e
	}

	if t.RefreshToken == "" {
		return "", validation.New(webConstant.AuthenticationNoIdentity)
	}

	if f := s.store.SaveToken(context.WithoutCancel(x), t); f != nil {
		return "", f
	}

	name, _, f := s.identity(x, t)

	return name, f
}

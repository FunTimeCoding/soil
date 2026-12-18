package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/web/authorization/mock_token_store"
	"github.com/funtimecoding/soil/pkg/web/unit/refresh_token_tester"
	"sync"
	"testing"
)

func TestRefreshTokenOpensItsDaemon(t *testing.T) {
	o := refresh_token_tester.New(t)
	token, e := o.Token(o.Authorizer(t.TempDir(), o.Store))
	assert.FatalOnError(t, e)
	verified, f := o.Gate.VerifyAccessToken(token, "bravo")
	assert.FatalOnError(t, f)
	assert.String(t, o.Gate.AdministratorIdentifier(), verified.Subject)
}

func TestRefreshTokenCacheServesAnotherProcess(t *testing.T) {
	o := refresh_token_tester.New(t)
	directory := t.TempDir()
	token, e := o.Token(o.Authorizer(directory, o.Store))
	assert.FatalOnError(t, e)
	again, f := o.Token(o.Authorizer(directory, o.Store))
	assert.FatalOnError(t, f)
	assert.String(t, token, again)
	assert.Count(t, 1, o.Store.Saved())
}

func TestRefreshTokenParallelRefreshesKeepSignIn(t *testing.T) {
	o := refresh_token_tester.New(t)
	directory := t.TempDir()
	var group sync.WaitGroup
	failures := make(chan error, 8)

	for range 8 {
		a := o.Authorizer(directory, o.Store)
		group.Go(
			func() {
				if _, e := o.Token(a); e != nil {
					failures <- e
				}
			},
		)
	}

	group.Wait()
	close(failures)

	for e := range failures {
		assert.FatalOnError(t, e)
	}

	_, e := o.Token(o.Authorizer(t.TempDir(), o.Store))
	assert.FatalOnError(t, e)
}

func TestRefreshTokenFinishesRefreshItsCallerLeft(t *testing.T) {
	o := refresh_token_tester.New(t)
	a := o.Authorizer(t.TempDir(), o.Store)
	_, e := o.Token(a)
	assert.FatalOnError(t, e)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	assert.FatalOnError(t, a.Renew(x))
	assert.Count(t, 2, o.Store.Saved())
}

func TestRefreshTokenWithoutSignInNamesLogin(t *testing.T) {
	o := refresh_token_tester.New(t)
	_, e := o.Token(o.Authorizer(t.TempDir(), mock_token_store.New(nil)))
	assert.String(
		t,
		join.Empty("not signed in at ", o.Gate.Issuer(), ": run gogate login"),
		e.Error(),
	)
}

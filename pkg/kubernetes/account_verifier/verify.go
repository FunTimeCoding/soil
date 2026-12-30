package account_verifier

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/web/authorization/actor"
	authentication "k8s.io/api/authentication/v1"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"slices"
	"strings"
)

func (v *Verifier) Verify(
	x context.Context,
	token string,
) (*actor.Actor, error) {
	r, e := v.client.AuthenticationV1().TokenReviews().Create(
		x,
		&authentication.TokenReview{
			Spec: authentication.TokenReviewSpec{
				Token:     token,
				Audiences: []string{v.audience},
			},
		},
		meta.CreateOptions{},
	)

	if e != nil {
		return nil, fmt.Errorf("review token: %w", e)
	}

	if !r.Status.Authenticated ||
		!slices.Contains(r.Status.Audiences, v.audience) {
		return nil, fmt.Errorf("token refused: %s", r.Status.Error)
	}

	account, okay := strings.CutPrefix(
		r.Status.User.Username,
		constant.ServiceAccountPrefix,
	)

	if !okay {
		return nil, fmt.Errorf(
			"not a service account: %s",
			r.Status.User.Username,
		)
	}

	name := strings.Replace(account, ":", "/", 1)

	if !slices.Contains(v.caller, name) {
		return nil, fmt.Errorf("service account not admitted: %s", name)
	}

	return actor.NewService(name), nil
}

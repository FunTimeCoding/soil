package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/kubernetes/account_verifier"
	"k8s.io/api/authentication/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
	kubernetes "k8s.io/client-go/testing"
	"testing"
)

func TestAdmittedAccountNamed(t *testing.T) {
	c := fake.NewClientset()
	var asked v1.TokenReviewSpec
	var answer v1.TokenReviewStatus
	var failure error
	c.PrependReactor(
		"create",
		"tokenreviews",
		func(a kubernetes.Action) (bool, runtime.Object, error) {
			r := a.(kubernetes.CreateAction).GetObject().(*v1.TokenReview)
			asked = r.Spec
			r.Status = answer

			return true, r, failure
		},
	)
	v := account_verifier.New(c, "alfa", []string{"bravo/charlie"})
	answer.Authenticated = true
	answer.Audiences = []string{"alfa"}
	answer.User.Username = "system:serviceaccount:bravo:charlie"
	a, e := v.Verify(t.Context(), "delta")
	assert.NoError(t, e)
	assert.String(t, "service", a.Kind)
	assert.String(t, "bravo/charlie", a.Identifier)
	assert.String(t, "delta", asked.Token)
	assert.Strings(t, []string{"alfa"}, asked.Audiences)
	refused := func(reason string) {
		t.Helper()
		_, f := v.Verify(t.Context(), "delta")
		assert.Error(t, f)
		assert.StringContains(t, reason, f.Error())
	}
	answer.User.Username = "system:serviceaccount:charlie:bravo"
	refused("not admitted: charlie/bravo")
	answer.User.Username = "bravo/charlie"
	refused("not a service account")
	answer.User.Username = "system:serviceaccount:bravo:charlie"
	answer.Audiences = nil
	refused("token refused")
	answer.Audiences = []string{"alfa"}
	answer.Authenticated = false
	refused("token refused")
	answer.Authenticated = true
	failure = errors.New("away")
	refused("review token")
}

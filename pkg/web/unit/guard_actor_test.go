package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/authorization/actor"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGuardActorSignedInUser(t *testing.T) {
	q := guard.WithSubject(
		httptest.NewRequest(http.MethodPost, "/cover", nil),
		"alfa-subject",
	)
	assert.Any(t, actor.NewUser("alfa-subject"), guard.Actor(q, "Kilo"))
}

func TestGuardActorDeclaredSession(t *testing.T) {
	assert.Any(
		t,
		actor.NewSession("Kilo"),
		guard.Actor(httptest.NewRequest(http.MethodPost, "/cover", nil), "Kilo"),
	)
}

func TestGuardActorNobody(t *testing.T) {
	assert.Any(
		t,
		actor.NewNone(),
		guard.Actor(httptest.NewRequest(http.MethodPost, "/cover", nil), ""),
	)
}

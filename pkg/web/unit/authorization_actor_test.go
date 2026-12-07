package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/authorization/actor"
	"testing"
)

func TestActorUserShownByKnownName(t *testing.T) {
	assert.String(
		t,
		"Alfa Bravo",
		actor.NewUser("alfa-subject").Shown(
			map[string]string{"alfa-subject": "Alfa Bravo"},
		),
	)
}

func TestActorSessionClaimingSubjectShownAsDeclared(t *testing.T) {
	assert.String(
		t,
		"alfa-subject",
		actor.NewSession("alfa-subject").Shown(
			map[string]string{"alfa-subject": "Alfa Bravo"},
		),
	)
}

func TestActorDeclaredNameIsSession(t *testing.T) {
	assert.Any(t, actor.NewSession("Alfa"), actor.NewDeclared("Alfa"))
}

func TestActorDeclaredNothingIsNone(t *testing.T) {
	assert.Any(t, actor.NewNone(), actor.NewDeclared(""))
}

func TestActorDeclaredServiceNamesService(t *testing.T) {
	assert.String(t, "service", actor.NewDeclaredService("alfa").Kind)
	assert.String(t, "alfa", actor.NewDeclaredService("alfa").Identifier)
	assert.Any(t, actor.NewNone(), actor.NewDeclaredService(""))
}

func TestActorUnknownUserShownBySubject(t *testing.T) {
	assert.String(
		t,
		"kilo-subject",
		actor.NewUser("kilo-subject").Shown(
			map[string]string{"alfa-subject": "Alfa Bravo"},
		),
	)
}

package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/unit/known_user_tester"
	"testing"
)

func TestKnownUserNameRecorded(t *testing.T) {
	known := known_user_tester.New(t)
	known.Record("alfa-subject", "Alfa Bravo")
	assert.Any(
		t,
		map[string]string{"alfa-subject": "Alfa Bravo"},
		known.Names("alfa-subject"),
	)
}

func TestKnownUserRenameWins(t *testing.T) {
	known := known_user_tester.New(t)
	known.Record("alfa-subject", "Alfa Bravo")
	known.Record("alfa-subject", "Alfa Charlie")
	assert.Any(
		t,
		map[string]string{"alfa-subject": "Alfa Charlie"},
		known.Names("alfa-subject"),
	)
}

func TestKnownUserNamesOnlyAskedSubjects(t *testing.T) {
	known := known_user_tester.New(t)
	known.Record("alfa-subject", "Alfa Bravo")
	known.Record("kilo-subject", "Kilo Lima")
	assert.Any(
		t,
		map[string]string{"alfa-subject": "Alfa Bravo"},
		known.Names("alfa-subject", "mike-subject"),
	)
}

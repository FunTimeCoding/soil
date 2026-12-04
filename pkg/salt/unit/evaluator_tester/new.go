package evaluator_tester

import (
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/salt/types/facts"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()
	f := facts.New()
	notation.MustDecode(
		fixture.Read(systemConstant.SaltPath, "minion_facts", "first.json"),
		f,
		false,
	)

	return &Tester{t: t, facts: f}
}

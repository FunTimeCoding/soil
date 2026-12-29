package propagation_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/unit/service_tester"
	"testing"
)

func New(
	t *testing.T,
	fixture string,
) *Tester {
	t.Helper()

	return &Tester{
		Tester: service_tester.New(t, service_tester.WithFixture(fixture)),
		t:      t,
	}
}

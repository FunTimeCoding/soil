package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/lite/zone/connection"
	"github.com/funtimecoding/soil/pkg/relational/lite/zone/statement"
	"github.com/funtimecoding/soil/pkg/relational/unit/relational_tester"
	"testing"
)

func TestZoneRefusesCallsWithoutContext(t *testing.T) {
	d := relational_tester.FallBackDatabase()
	defer errors.PanicClose(d)
	c, e := d.Conn(t.Context())
	assert.NoError(t, e)
	defer errors.PanicClose(c)
	assert.NoError(
		t,
		c.Raw(
			func(v any) error {
				n := v.(*connection.Connection)
				_, f := n.Begin()
				assert.Error(t, f)
				_, g := n.Prepare("SELECT 1")
				assert.Error(t, g)
				p, h := n.PrepareContext(t.Context(), "SELECT 1")
				assert.NoError(t, h)
				defer errors.PanicClose(p)
				s := p.(*statement.Statement)
				_, i := s.Exec(nil)
				assert.Error(t, i)
				_, j := s.Query(nil)
				assert.Error(t, j)

				return nil
			},
		),
	)
}

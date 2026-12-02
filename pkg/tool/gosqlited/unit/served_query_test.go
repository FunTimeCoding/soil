package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/unit/base"
	"testing"
)

func TestModelContextQueryCountsChanged(t *testing.T) {
	b := base.New(t)
	c := b.Tools()
	var v client.Execution
	notation.MustDecodeBytes(
		[]byte(
			c.MustCallTool(
				constant.Query,
				map[string]any{
					constant.SqlParameter: "UPDATE pet SET name = 'delta'",
				},
			),
		),
		&v,
		false,
	)
	assert.Integer[int64](t, 2, v.Changed)
	assert.False(t, v.RolledBack)
}

func TestClientQueryRoundTripsRows(t *testing.T) {
	v, e := base.New(t).Client().Query(
		t.Context(),
		client.QueryJSONRequestBody{Sql: "SELECT name FROM owner"},
	)
	assert.FatalOnError(t, e)
	assert.Any(t, "alfa", v.Rows[0][0])
	assert.False(t, v.Truncated)
}

func TestClientQuerySyntaxErrorIsCallersMistake(t *testing.T) {
	_, e := base.New(t).Client().Query(
		t.Context(),
		client.QueryJSONRequestBody{Sql: "SELEC 1"},
	)
	assert.True(t, validation.Is(e))
}

func TestClientExplainOfWriteForbidden(t *testing.T) {
	_, e := base.New(t).Client().Explain(
		t.Context(),
		client.ExplainJSONRequestBody{Sql: "SELECT 1; DELETE FROM pet"},
	)
	assert.True(t, forbidden.Is(e))
}

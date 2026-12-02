package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/unit/service_tester"
	"strings"
	"testing"
)

func TestQueryAnswersSelectedRows(t *testing.T) {
	v, e := service_tester.New(t).Query().Query(
		t.Context(),
		"alfa",
		"SELECT name FROM pet ORDER BY name",
	)
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{"name"}, v.Columns)
	assert.Count(t, 2, v.Rows)
	assert.Any(t, "charlie", v.Rows[1][0])
	assert.Integer[int64](t, 0, v.Changed)
	assert.False(t, v.Truncated)
	assert.False(t, v.RolledBack)
}

func TestQueryCountsRowsEachCallChanged(t *testing.T) {
	s := service_tester.New(t)
	v, e := s.Query().Query(
		t.Context(),
		"alfa",
		"UPDATE pet SET name = upper(name); DELETE FROM pet WHERE name = 'CHARLIE'",
	)
	assert.FatalOnError(t, e)
	assert.Integer[int64](t, 3, v.Changed)
	assert.Integer(t, 1, s.Count("alfa", "pet"))
	again, f := s.Query().Query(
		t.Context(),
		"alfa",
		"UPDATE pet SET name = 'delta'",
	)
	assert.FatalOnError(t, f)
	assert.Integer[int64](t, 1, again.Changed)
}

func TestQueryRunsEveryStatementAnswersLast(t *testing.T) {
	v, e := service_tester.New(t).Query().Query(
		t.Context(),
		"alfa",
		"INSERT INTO owner (name) VALUES ('delta'); SELECT name FROM owner ORDER BY id",
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 2, v.Rows)
	assert.Any(t, "delta", v.Rows[1][0])
	assert.Integer[int64](t, 1, v.Changed)
}

func TestQueryTruncatesBeyondRowLimit(t *testing.T) {
	s := service_tester.New(t)
	s.Exec(
		"alfa",
		"WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 1001) INSERT INTO owner (name) SELECT 'owner' || i FROM n",
	)
	over, e := s.Query().Query(t.Context(), "alfa", "SELECT id FROM owner")
	assert.FatalOnError(t, e)
	assert.Count(t, 1000, over.Rows)
	assert.True(t, over.Truncated)
	exact, f := s.Query().Query(
		t.Context(),
		"alfa",
		"SELECT id FROM owner LIMIT 1000",
	)
	assert.FatalOnError(t, f)
	assert.Count(t, 1000, exact.Rows)
	assert.False(t, exact.Truncated)
}

func TestQueryRollsBackTransactionLeftOpen(t *testing.T) {
	s := service_tester.New(t)
	v, e := s.Query().Query(
		t.Context(),
		"alfa",
		"BEGIN; INSERT INTO owner (name) VALUES ('delta')",
	)
	assert.FatalOnError(t, e)
	assert.True(t, v.RolledBack)
	assert.Integer(t, 1, s.Count("alfa", "owner"))
	s.Exec("alfa", "INSERT INTO owner (name) VALUES ('echo')")
	assert.Integer(t, 2, s.Count("alfa", "owner"))
}

func TestQueryCommitsTransactionWithinCall(t *testing.T) {
	s := service_tester.New(t)
	v, e := s.Query().Query(
		t.Context(),
		"alfa",
		"BEGIN; INSERT INTO owner (name) VALUES ('delta'); COMMIT",
	)
	assert.FatalOnError(t, e)
	assert.False(t, v.RolledBack)
	assert.Integer(t, 2, s.Count("alfa", "owner"))
}

func TestQueryRefusalRollsBackItsTransaction(t *testing.T) {
	s := service_tester.New(t)
	_, e := s.Query().Query(
		t.Context(),
		"alfa",
		"BEGIN; INSERT INTO owner (name) VALUES ('delta'); INSERT INTO pet (owner) VALUES (99)",
	)
	assert.True(t, conflict.Is(e))
	assert.Integer(t, 1, s.Count("alfa", "owner"))
	s.Exec("alfa", "INSERT INTO owner (name) VALUES ('echo')")
}

func TestQueryOrphanRefusedByForeignKey(t *testing.T) {
	s := service_tester.New(t)
	_, e := s.Query().Query(
		t.Context(),
		"alfa",
		"INSERT INTO pet (owner, name) VALUES (99, 'delta')",
	)
	assert.FatalNotNil(t, e)
	assert.True(t, conflict.Is(e))
	assert.StringContains(t, "FOREIGN KEY", e.Error())
	assert.Integer(t, 2, s.Count("alfa", "pet"))
}

func TestQuerySyntaxErrorIsCallersMistake(t *testing.T) {
	_, e := service_tester.New(t).Query().Query(t.Context(), "alfa", "SELEC 1")
	assert.True(t, validation.Is(e))
}

func TestExplainShowsPlanThroughIndex(t *testing.T) {
	v, e := service_tester.New(t).Query().Explain(
		t.Context(),
		"alfa",
		"SELECT name FROM pet WHERE owner = 1",
	)
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{"id", "parent", "notused", "detail"}, v.Columns)
	var plan []string

	for _, r := range v.Rows {
		plan = append(plan, r[3].(string))
	}

	assert.StringContains(t, "pet_owner", strings.Join(plan, " "))
}

func TestExplainRefusesStatementThatWrites(t *testing.T) {
	s := service_tester.New(t)
	_, e := s.Query().Explain(t.Context(), "alfa", "SELECT 1; DELETE FROM pet")
	assert.True(t, forbidden.Is(e))
	assert.Integer(t, 2, s.Count("alfa", "pet"))
}

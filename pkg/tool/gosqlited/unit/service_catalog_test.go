package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/unit/service_tester"
	"testing"
)

func TestListTablesNamesTablesAndViews(t *testing.T) {
	v, e := service_tester.New(t).Catalog().ListTables(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	assert.Count(t, 3, v.Rows)
	assert.Any(t, "owner", v.Rows[0][0])
	assert.Any(t, "pet", v.Rows[1][0])
	assert.Any(t, "pet_name", v.Rows[2][0])
	assert.Any(t, "view", v.Rows[2][1])
}

func TestDescribeTableListsColumnsInOrder(t *testing.T) {
	v, e := service_tester.New(t).Catalog().DescribeTable(
		t.Context(),
		"alfa",
		"pet",
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 4, v.Rows)
	assert.Any(t, "id", v.Rows[0][0])
	assert.Any(t, int64(1), v.Rows[0][4])
	assert.Any(t, "name", v.Rows[2][0])
	assert.Any(t, "'unnamed'", v.Rows[2][3])
}

func TestListIndexesShowsAutomaticAndDeclared(t *testing.T) {
	s := service_tester.New(t)
	owner, e := s.Catalog().ListIndexes(t.Context(), "alfa", "owner")
	assert.FatalOnError(t, e)
	assert.Count(t, 1, owner.Rows)
	assert.Any(t, "sqlite_autoindex_owner_1", owner.Rows[0][0])
	assert.Any(t, int64(1), owner.Rows[0][1])
	assert.Any(t, "u", owner.Rows[0][2])
	assert.Nil(t, owner.Rows[0][3])
	pet, f := s.Catalog().ListIndexes(t.Context(), "alfa", "pet")
	assert.FatalOnError(t, f)
	assert.Count(t, 1, pet.Rows)
	assert.Any(t, "c", pet.Rows[0][2])
	assert.Any(t, "CREATE INDEX pet_owner ON pet(owner)", pet.Rows[0][3])
}

func TestTableSizesCountsRowsLargestFirst(t *testing.T) {
	v, e := service_tester.New(t).Catalog().TableSizes(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	assert.Strings(
		t,
		[]string{"table_name", "row_count", "total_bytes"},
		v.Columns,
	)
	assert.Count(t, 2, v.Rows)
	assert.Any(t, "pet", v.Rows[0][0])
	assert.Any(t, int64(2), v.Rows[0][1])
	assert.Any(t, "owner", v.Rows[1][0])
	assert.Any(t, int64(1), v.Rows[1][1])
	assert.True(t, v.Rows[0][2].(int64) > v.Rows[1][2].(int64))
}

func TestTableSizesCountsTableWithQuoteInName(t *testing.T) {
	s := service_tester.New(t)
	s.Exec(
		"alfa",
		`CREATE TABLE "it's ""odd""" (id INTEGER)`,
		`INSERT INTO "it's ""odd""" VALUES (1), (2), (3)`,
	)
	v, e := s.Catalog().TableSizes(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	var count any

	for _, r := range v.Rows {
		if r[0] == `it's "odd"` {
			count = r[1]
		}
	}

	assert.Any(t, int64(3), count)
}

func TestCatalogueTableNameTravelsAsArgument(t *testing.T) {
	v, e := service_tester.New(t).Catalog().DescribeTable(
		t.Context(),
		"alfa",
		"pet') --",
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 0, v.Rows)
}

func TestCatalogueAnswersFromNamedInstance(t *testing.T) {
	s := service_tester.New(t, service_tester.WithInstances("alfa", "bravo"))
	s.Exec("bravo", "CREATE TABLE extra (id INTEGER)")
	alfa, e := s.Catalog().ListTables(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	bravo, f := s.Catalog().ListTables(t.Context(), "bravo")
	assert.FatalOnError(t, f)
	assert.Count(t, 3, alfa.Rows)
	assert.Count(t, 4, bravo.Rows)
}

func TestCatalogueUnknownInstanceNotFound(t *testing.T) {
	_, e := service_tester.New(t).Catalog().ListTables(t.Context(), "charlie")
	assert.True(t, not_found.Is(e))
}

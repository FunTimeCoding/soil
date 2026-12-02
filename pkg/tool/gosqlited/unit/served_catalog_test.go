package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	inventoryConstant "github.com/funtimecoding/soil/pkg/inventory/constant"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/unit/service_tester"
	"testing"
)

func TestModelContextTablesNeedSelectedInstance(t *testing.T) {
	c := base.New(t, service_tester.WithInstances("alfa", "bravo")).Tools()
	assert.StringContains(
		t,
		"no instance selected",
		c.MustCallToolError(constant.ListTables, nil),
	)
	c.MustCallTool(
		inventoryConstant.UseInstance,
		map[string]any{inventoryConstant.InstanceParameter: "bravo"},
	)
	var v client.QueryResult
	notation.MustDecodeBytes(
		[]byte(c.MustCallTool(constant.ListTables, nil)),
		&v,
		false,
	)
	assert.Count(t, 3, v.Rows)
}

func TestModelContextDescribesTable(t *testing.T) {
	c := base.New(t).Tools()
	var v client.QueryResult
	notation.MustDecodeBytes(
		[]byte(
			c.MustCallTool(
				constant.DescribeTable,
				map[string]any{constant.TableParameter: "owner"},
			),
		),
		&v,
		false,
	)
	assert.Count(t, 2, v.Rows)
	assert.Any(t, "name", v.Rows[1][0])
	assert.Any(t, 1.0, v.Rows[1][2])
}

func TestClientReadsTableSizesThroughMount(t *testing.T) {
	v, e := base.New(t).Client().TableSizes(
		t.Context(),
		&client.TableSizesParams{},
	)
	assert.FatalOnError(t, e)
	assert.Any(t, "pet", v.Rows[0][0])
	assert.Any(t, 2.0, v.Rows[0][1])
}

func TestClientListsInstancesWithPaths(t *testing.T) {
	b := base.New(t, service_tester.WithInstances("alfa", "bravo"))
	v, e := b.Client().ListInstances(t.Context())
	assert.FatalOnError(t, e)
	assert.Count(t, 2, v)
	assert.String(t, "bravo", v[1].Name)
	assert.String(t, b.Path("bravo"), v[1].Path)
}

func TestClientUnknownInstanceNotFound(t *testing.T) {
	_, e := base.New(t).Client().ListIndexes(
		t.Context(),
		&client.ListIndexesParams{Instance: new("charlie"), Table: "pet"},
	)
	assert.True(t, not_found.Is(e))
}

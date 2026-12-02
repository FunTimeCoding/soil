package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/relational/types/result"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/unit/base"
	"testing"
)

func TestModelContextAnswersColumnsAndRows(t *testing.T) {
	b := base.New(t)
	s := b.Served()
	b.Alfa().SeedResult(
		"SELECT a.id, b.id",
		result.New([]string{"id", "id"}, [][]any{{1, 7}}),
	)
	c := s.Connect(t)
	defer c.Close()
	var v client.QueryResult
	notation.MustDecodeBytes(
		[]byte(
			c.MustCallTool(
				constant.Query,
				map[string]any{"sql": "SELECT a.id, b.id"},
			),
		),
		&v,
		false,
	)
	assert.Count(t, 2, v.Columns)
	assert.Any(t, 7.0, v.Rows[0][1])
}

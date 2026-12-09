package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/relational/types/result"
	gopostgresd "github.com/funtimecoding/soil/pkg/tool/gopostgresd/client"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gopostgresd/unit/service_tester"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"testing"
)

func TestClientReadsColumnsAndRowsThroughMount(t *testing.T) {
	b := base.New(t)
	s := b.Served()
	b.Alfa().SeedResult(
		"SELECT a.id, b.id",
		result.New([]string{"id", "id"}, [][]any{{1.0, 7.0}}),
	)
	c := gopostgresd.New(
		locator.New(webConstant.Localhost).Insecure().Port(s.Port),
		bearer.New(generativeConstant.ModelContextTestToken),
	)
	t.Cleanup(c.Close)
	v, e := c.Query(
		t.Context(),
		client.QueryJSONRequestBody{
			Instance: new("alfa"),
			Sql:      "SELECT a.id, b.id",
		},
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 2, v.Columns)
	assert.Any(t, 7.0, v.Rows[0][1])
}

func TestClientClassifiesRefusalThroughMount(t *testing.T) {
	b := base.New(t)
	b.Alfa().Failure = service_tester.SyntaxRefusal()
	s := b.Served()
	c := gopostgresd.New(
		locator.New(webConstant.Localhost).Insecure().Port(s.Port),
		bearer.New(generativeConstant.ModelContextTestToken),
	)
	t.Cleanup(c.Close)
	_, e := c.Query(
		t.Context(),
		client.QueryJSONRequestBody{Instance: new("alfa"), Sql: "SELEC 1"},
	)
	assert.True(t, validation.Is(e))
}

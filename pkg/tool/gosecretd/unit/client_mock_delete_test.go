package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/client"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/face"
	generated "github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/unit/base"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"testing"
)

func TestMockAnswersDeleteAsDaemonDoes(t *testing.T) {
	c := client.New(
		locator.New("localhost").Port(base.New(t).Served().Port).Insecure(),
		bearer.New(generativeConstant.ModelContextTestToken),
	)
	defer c.Close()
	m := mock_client.New()
	x := t.Context()

	for _, f := range []face.Client{c, m} {
		_, e := f.PutSecret(
			x,
			&generated.PutSecretParams{Path: "alfa/bravo"},
			generated.PutSecretJSONRequestBody{
				Values: map[string]string{"CHARLIE": "delta-value"},
			},
		)
		assert.FatalOnError(t, e)
		_, g := f.DeleteSecret(
			x,
			&generated.DeleteSecretParams{Path: "alfa/bravo"},
		)
		assert.True(t, conflict.Is(g))
		assert.StringContains(t, "alfa/bravo still holds CHARLIE", g.Error())
		_, h := f.DeleteSecret(
			x,
			&generated.DeleteSecretParams{Path: "alfa/missing"},
		)
		assert.True(t, not_found.Is(h))
		_, i := f.DeleteSecretValue(
			x,
			&generated.DeleteSecretValueParams{
				Path: "alfa/bravo",
				Key:  "CHARLIE",
			},
		)
		assert.FatalOnError(t, i)
		v, j := f.DeleteSecret(
			x,
			&generated.DeleteSecretParams{Path: "alfa/bravo"},
		)
		assert.FatalOnError(t, j)
		assert.String(t, "alfa/bravo", v.Path)
		_, k := f.ShowSecret(x, &generated.ShowSecretParams{Path: "alfa/bravo"})
		assert.True(t, not_found.Is(k))
	}
}

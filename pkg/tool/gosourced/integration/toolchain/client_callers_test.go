package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/callers_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/unit/base"
	"testing"
)

func TestClientReadsCallers(t *testing.T) {
	c := base.New(
		t,
		base.WithModule("echo", callers_tester.New(t).Prepare().Directory),
	).DaemonClient(generativeConstant.ModelContextTestToken)
	ask := func(
		module string,
		name string,
	) (client.Callers, error) {
		return c.GetCallers(
			t.Context(),
			&client.GetCallersParams{
				Module:  &module,
				Package: "example/pkg/face",
				Type:    name,
			},
		)
	}
	r, e := ask("echo", "Runner")
	assert.NoError(t, e)
	assert.Count(t, 1, r.Methods)
	assert.String(t, "Run", r.Methods[0].Name)
	assert.Integer(t, 2, r.Methods[0].Total)
	assert.String(t, "Start", r.Methods[0].Callers[0].Function)
	assert.Strings(t, []string{"example/pkg/face.Control"}, r.Embeds)
	assert.Strings(t, []string{"Skip"}, r.Uncalled)
	_, f := ask("nobody", "Runner")
	assert.True(t, not_found.Is(f))
	_, g := ask("echo", "Nothing")
	assert.True(t, validation.Is(g))
}

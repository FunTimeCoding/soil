package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/client"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/face"
	generated "github.com/funtimecoding/soil/pkg/tool/gojellyfind/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/unit/base"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestClientCoversEveryOperation(t *testing.T) {
	s, e := server.GetSpec()
	assert.FatalOnError(t, e)
	methods := reflect.TypeFor[face.Client]()
	var missing []string

	for _, p := range s.Paths.Map() {
		for _, o := range p.Operations() {
			name := join.Empty(
				strings.ToUpper(o.OperationID[:1]),
				o.OperationID[1:],
			)

			if _, okay := methods.MethodByName(name); !okay {
				missing = append(missing, name)
			}
		}
	}

	slices.Sort(missing)
	assert.String(t, "", strings.Join(missing, ", "))
}

func TestClientAndMockHoldFace(t *testing.T) {
	c := client.New(locator.New("gojellyfind.test"), bearer.New("token"))
	defer c.Close()
	m := mock_client.New(t)

	for _, f := range []face.Client{c, m} {
		assert.NotNil(t, f)
	}
}

func TestClientRoundTripsThroughDaemon(t *testing.T) {
	s := base.New(t)
	c := client.New(
		locator.New("localhost").Port(s.Served().Port).Insecure(),
		bearer.New(generativeConstant.ModelContextTestToken),
	)
	defer c.Close()
	x := t.Context()
	assert.FatalOnError(t, c.Reachable(x))
	_, e := c.ListSessions(x)
	assert.FatalOnError(t, e)
	_, f := c.GetItem(x, "charlie")
	assert.True(t, not_found.Is(f))
	g := c.SetVolume(x, "delta", generated.SetVolumeJSONRequestBody{Level: 101})
	assert.True(t, validation.Is(g))
}

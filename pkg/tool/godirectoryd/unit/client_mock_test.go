package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/client"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/client/mock_client"
	generated "github.com/funtimecoding/soil/pkg/tool/godirectoryd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/unit/client_tester"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"testing"
)

func TestMockAnswersDirectoryAsDaemonDoes(t *testing.T) {
	s := base.New(t).Served()
	c := client.New(
		locator.New("localhost").Port(s.Port).Insecure(),
		bearer.New(generativeConstant.ModelContextTestToken),
	)
	defer c.Close()
	m := mock_client.New(t)
	served := client_tester.DirectoryAnswers(t.Context(), c)
	assert.Count(t, 25, served)
	assert.Strings(t, served, client_tester.DirectoryAnswers(t.Context(), m))
}

func TestMockKeepsPasswordItWasGiven(t *testing.T) {
	m := mock_client.New(t)
	client_tester.DirectoryAnswers(t.Context(), m)
	assert.Count(t, 0, m.Passwords)
	_, e := m.PostUser(
		t.Context(),
		generated.PostUserJSONRequestBody{
			Account:  "golf",
			Password: new("hotel"),
		},
	)
	assert.FatalOnError(t, e)
	assert.String(t, "hotel", m.Passwords["golf"])
}

func TestMockFailsOnlyMethodItIsToldTo(t *testing.T) {
	m := mock_client.New(t)
	m.Fail(m.GetUserAccount, errors.New("account refused"))
	_, e := m.GetUser(t.Context())
	assert.FatalOnError(t, e)
	_, f := m.GetUserAccount(t.Context(), "alfa")
	assert.String(t, "account refused", f.Error())
}

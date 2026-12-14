package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/flow_tester"
	"testing"
)

func TestRegistrationReturnsClientCredentials(t *testing.T) {
	o := flow_tester.New(t)
	result := o.Register([]string{"https://localhost/callback"})
	assert.StringContains(t, "-", result.ClientIdentifier)
	assert.StringContains(t, "-", result.ClientSecret)
	assert.Integer(t, 1, len(result.RedirectLocators))
	assert.String(t, "https://localhost/callback", result.RedirectLocators[0])
}

func TestRegistrationCreatesUniqueClients(t *testing.T) {
	o := flow_tester.New(t)
	first := o.Register([]string{"https://localhost/a"})
	second := o.Register([]string{"https://localhost/b"})

	if first.ClientIdentifier == second.ClientIdentifier {
		t.Fatal("expected different client identifiers")
	}
}

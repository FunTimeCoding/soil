package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/flow_tester"
	"net/http"
	"testing"
)

func TestClientSignsInAgainstGogated(t *testing.T) {
	o := flow_tester.New(t)
	assert.String(t, o.AdministratorIdentifier(), o.Authenticate())
}

func TestClientHandsGogatedProfileToHook(t *testing.T) {
	o := flow_tester.New(t)
	o.Authenticate()
	u := o.AuthenticatedUser()
	assert.String(t, o.AdministratorIdentifier(), u.Subject)
	assert.String(t, "admin@test.internal", u.Name)
	assert.String(t, "admin@test.internal", u.Mail)
}

func TestAdministratorSignsInThroughOwnClient(t *testing.T) {
	status, body := flow_tester.New(t).AuthenticateAdministrator()
	assert.Integer(t, http.StatusOK, status)
	assert.StringContains(t, "Clients", body)
}

func TestClientPageWithoutSessionSendsToSignIn(t *testing.T) {
	status, location := flow_tester.New(t).UnsignedPage()
	assert.Integer(t, http.StatusFound, status)
	assert.String(t, "/login?return=%2F", location)
}

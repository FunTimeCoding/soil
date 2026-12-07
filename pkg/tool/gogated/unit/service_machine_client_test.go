package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"testing"
)

func TestMachineClientKeepsChosenName(t *testing.T) {
	b := base.New(t)
	r, e := b.Service().RegisterMachineClient("alfa", []string{"bravo"})
	assert.FatalOnError(t, e)
	assert.String(t, "alfa", r.ClientIdentifier)
	row, f := b.Store().ClientRow("alfa")
	assert.FatalOnError(t, f)
	assert.String(t, "client_credentials", row.GrantTypes)
	assert.String(t, "bravo", row.Audiences)
	assert.String(t, "", row.RedirectLocators)
}

func TestMachineClientNameTakenRefused(t *testing.T) {
	b := base.New(t)
	_, e := b.Service().RegisterMachineClient("alfa", []string{"bravo"})
	assert.FatalOnError(t, e)
	_, f := b.Service().RegisterMachineClient("alfa", []string{"charlie"})
	assert.True(t, conflict.Is(f))
}

func TestMachineClientNeedsNameAndDaemon(t *testing.T) {
	b := base.New(t)
	_, e := b.Service().RegisterMachineClient("", []string{"bravo"})
	assert.True(t, validation.Is(e))
	_, f := b.Service().RegisterMachineClient("alfa", nil)
	assert.True(t, validation.Is(f))
}

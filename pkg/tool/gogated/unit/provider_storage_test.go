package unit

import (
	"authelia.com/provider/oauth2"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/store/provider_storage"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"testing"
)

func TestDynamicRegistrationUnsupported(t *testing.T) {
	s := provider_storage.New(base.New(t).Store())
	assert.ErrorIs(
		t,
		s.CreateClient(t.Context(), &oauth2.DefaultClient{ID: "alfa"}),
		oauth2.ErrRegistrationNotSupported,
	)
	assert.ErrorIs(
		t,
		s.UpdateClient(t.Context(), "alfa", &oauth2.DefaultClient{ID: "alfa"}),
		oauth2.ErrRegistrationNotSupported,
	)
	assert.ErrorIs(
		t,
		s.DeleteClient(t.Context(), "alfa"),
		oauth2.ErrRegistrationNotSupported,
	)
}

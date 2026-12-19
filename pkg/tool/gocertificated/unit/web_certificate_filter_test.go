package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/base"
	"net/http"
	"testing"
)

func TestCertificatesRefuseLimitOfZeroOverRest(t *testing.T) {
	r, e := base.New(t).GeneratedClient().GetCertificatesWithResponse(
		t.Context(),
		&client.GetCertificatesParams{Limit: new(0)},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, http.StatusBadRequest, r.StatusCode())
}

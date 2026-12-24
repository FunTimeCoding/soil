package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/server_tester"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/service_tester"
	"testing"
)

func TestRevokingTwiceFindsNothingSecondTime(t *testing.T) {
	v := service_tester.New(t).Chain()
	r, _, e := v.IssueCertificate(
		t.Context(),
		server_tester.LeafBody(
			constant.FixtureCommonName,
			[]string{constant.FixtureHost},
		),
	)
	assert.NoError(t, e)
	first, f := v.Revoke(t.Context(), r.Serial)
	assert.NoError(t, f)
	assert.NotNil(t, first.Revoked)
	_, g := v.Revoke(t.Context(), r.Serial)
	assert.True(t, not_found.Is(g))
}

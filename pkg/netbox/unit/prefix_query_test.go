package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/types/prefix_query"
	"github.com/funtimecoding/soil/pkg/netbox/unit/netbox_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func TestPrefixQueryReadsByNetworkAndDescription(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(constant.FixturePrefixList),
		upstream_server.WithObject(),
	)
	c := netbox_tester.New(t, s.URL)
	networked, e := c.Prefix(
		t.Context(),
		prefix_query.New().Network("10.0.1.0/24"),
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, 2, int(networked.Identifier))
	described, f := c.Prefix(
		t.Context(),
		prefix_query.New().Description("Alfa"),
	)
	assert.FatalOnError(t, f)
	assert.String(t, "10.0.0.0/24", described.Network)
}

func TestPrefixQuerySharedDescriptionIsAmbiguous(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(constant.FixturePrefixList),
		upstream_server.WithObject(),
	)
	_, e := netbox_tester.New(t, s.URL).Prefix(
		t.Context(),
		prefix_query.New().Description("Bravo"),
	)
	assert.True(t, ambiguous.Is(e))
}

func TestPrefixQueryUnknownNetworkIsNotFound(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(constant.FixturePrefixList),
		upstream_server.WithObject(),
	)
	_, e := netbox_tester.New(t, s.URL).Prefix(
		t.Context(),
		prefix_query.New().Network("192.0.2.0/24"),
	)
	assert.True(t, not_found.Is(e))
}

func TestPrefixQueryWithoutCriterionIsRefused(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithAnswer(constant.FixturePrefixList),
		upstream_server.WithObject(),
	)
	_, e := netbox_tester.New(t, s.URL).Prefix(t.Context(), prefix_query.New())
	assert.True(t, validation.Is(e))
}

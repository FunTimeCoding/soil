package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/tag"
	"testing"
)

func TestExactMatchesOneName(t *testing.T) {
	rows := []*tag.Tag{{Name: "alfa"}, {Name: "bravo"}}
	result, e := name_match.Exact(
		rows,
		"alfa",
		func(v *tag.Tag) string { return v.Name },
		constant.TagKind,
	)
	assert.FatalOnError(t, e)
	assert.Any(t, rows[0], result)
}

func TestExactRefusesMissingName(t *testing.T) {
	_, e := name_match.Exact(
		[]*tag.Tag{{Name: "bravo"}},
		"alfa",
		func(v *tag.Tag) string { return v.Name },
		constant.TagKind,
	)
	assert.True(t, not_found.Is(e))
	assert.String(t, "tag not found: alfa", e.Error())
}

func TestExactRefusesNameHeldTwice(t *testing.T) {
	_, e := name_match.Exact(
		[]*tag.Tag{{Name: "alfa"}, {Name: "alfa"}},
		"alfa",
		func(v *tag.Tag) string { return v.Name },
		constant.TagKind,
	)
	assert.True(t, ambiguous.Is(e))
	assert.String(t, "netbox holds more than one tag named alfa", e.Error())
}

func TestExactRefusesNameDifferingInCase(t *testing.T) {
	_, e := name_match.Exact(
		[]*tag.Tag{{Name: "Alfa"}},
		"alfa",
		func(v *tag.Tag) string { return v.Name },
		constant.TagKind,
	)
	assert.True(t, not_found.Is(e))
}

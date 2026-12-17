package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/keepass"
	"github.com/funtimecoding/soil/pkg/keepass/types/entry_query"
	"github.com/funtimecoding/soil/pkg/keepass/types/group_query"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/unit/database_tester"
	"github.com/tobischo/gokeepasslib/v3"
	"testing"
)

func TestEntryQueryNarrowsTitleByUser(t *testing.T) {
	c := keepass.MustNew(database_tester.New(t).Write(), "secret")
	titled, _, e := c.Entry(entry_query.New().Title("Forge"))
	assert.FatalOnError(t, e)
	assert.String(t, "hunter2", titled.GetPassword())
	narrowed, _, f := c.Entry(entry_query.New().Title("Forge").User("alfa"))
	assert.FatalOnError(t, f)
	assert.String(t, "hunter2", narrowed.GetPassword())
	other, _, g := c.Entry(entry_query.New().Title("Forge").User("bravo"))
	assert.FatalOnError(t, g)
	assert.Nil(t, other)
}

func TestEntryQuerySharedTitleIsAmbiguous(t *testing.T) {
	c := keepass.MustNew(database_tester.New(t).Write(), "secret")
	root, e := c.Group(group_query.New().Path("Root"))
	assert.FatalOnError(t, e)
	twin := gokeepasslib.NewEntry()
	twin.Values = append(
		twin.Values,
		keepass.NewValue(constant.TitleKey, "Forge", false),
	)
	root.Entries = append(root.Entries, twin)
	_, _, f := c.Entry(entry_query.New().Title("Forge"))
	assert.True(t, ambiguous.Is(f))
}

func TestGroupQueryReadsByPathAndName(t *testing.T) {
	c := keepass.MustNew(database_tester.New(t).Write(), "secret")
	pathed, e := c.Group(group_query.New().Path("Root/Environment"))
	assert.FatalOnError(t, e)
	named, f := c.Group(group_query.New().Name(constant.EnvironmentGroup))
	assert.FatalOnError(t, f)
	assert.True(t, pathed == named)
}

func TestGroupQuerySharedNameIsAmbiguous(t *testing.T) {
	c := keepass.MustNew(database_tester.New(t).Write(), "secret")
	root, e := c.Group(group_query.New().Path("Root"))
	assert.FatalOnError(t, e)
	twin := gokeepasslib.NewGroup()
	twin.Name = constant.EnvironmentGroup
	root.Groups = append(root.Groups, twin)
	_, f := c.Group(group_query.New().Name(constant.EnvironmentGroup))
	assert.True(t, ambiguous.Is(f))
}

func TestKeepassQueriesWithoutCriterionAreRefused(t *testing.T) {
	c := keepass.MustNew(database_tester.New(t).Write(), "secret")
	_, _, e := c.Entry(entry_query.New())
	assert.True(t, validation.Is(e))
	_, f := c.Group(group_query.New())
	assert.True(t, validation.Is(f))
}

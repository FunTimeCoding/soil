package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/brave"
	"github.com/funtimecoding/soil/pkg/brave/constant"
	"github.com/funtimecoding/soil/pkg/brave/unit/brave_tester"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"testing"
)

func TestBookmarkFileIsReadFromItsProfile(t *testing.T) {
	s := brave_tester.Settings(
		t,
		constant.FixtureSignedIn,
		constant.FixtureBookmarkBar,
	)
	b, e := brave.Bookmark(s, constant.DefaultProfile)
	assert.FatalOnError(t, e)
	assert.String(t, "https://example.org/kid", b.Root.Bar.Children[0].Locator)
}

func TestMissingSettingsAreError(t *testing.T) {
	_, e := brave.Bookmark(t.TempDir(), constant.DefaultProfile)
	assert.NotNil(t, e)
}

func TestUnknownProfileIsNotFound(t *testing.T) {
	s := brave_tester.Settings(
		t,
		constant.FixtureSignedIn,
		constant.FixtureBookmarkBar,
	)
	_, e := brave.Profile(s, "Profile 9")
	assert.True(t, not_found.Is(e))
}

func TestMissingBookmarkFileIsError(t *testing.T) {
	s := brave_tester.Settings(t, constant.FixtureSignedIn, "")
	_, e := brave.Bookmark(s, constant.DefaultProfile)
	assert.NotNil(t, e)
}

func TestBrokenBookmarkFileIsError(t *testing.T) {
	s := brave_tester.Settings(t, constant.FixtureSignedIn, "{roots")
	_, e := brave.Bookmark(s, constant.DefaultProfile)
	assert.NotNil(t, e)
}

func TestUndecodableAccountsAreError(t *testing.T) {
	s := brave_tester.Settings(
		t,
		constant.FixtureBrokenAccounts,
		constant.FixtureBookmarkBar,
	)
	_, e := brave.Profiles(s)
	assert.NotNil(t, e)
}

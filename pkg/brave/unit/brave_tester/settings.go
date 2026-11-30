package brave_tester

import (
	"github.com/funtimecoding/soil/pkg/brave/constant"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"path/filepath"
	"testing"
)

func Settings(
	t *testing.T,
	preferences string,
	bookmarks string,
) string {
	t.Helper()
	result := t.TempDir()
	profile := filepath.Join(result, constant.DefaultProfile)
	system_tester.New(t).Write(profile, constant.PreferencesFile, preferences)

	if bookmarks != "" {
		system_tester.New(t).Write(profile, constant.BookmarksFile, bookmarks)
	}

	return result
}

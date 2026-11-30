package whitelist_tester

import (
	browserConstant "github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/event/mock_notifier"
	"path/filepath"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()

	return &Tester{
		Profile: filepath.Join(
			t.TempDir(),
			browserConstant.LadybirdDatabaseFile,
		),
		Notifier: mock_notifier.New(),
		t:        t,
	}
}

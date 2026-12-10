package grant_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/client/mock_client"
	"testing"
	"time"
)

func New(t *testing.T) *Tester {
	t.Helper()
	result := &Tester{
		t:         t,
		Mock:      mock_client.New(t),
		Session:   "grant-session",
		Directory: t.TempDir(),
	}
	result.Mock.Join(result.Session, 1, time.Now())

	return result
}

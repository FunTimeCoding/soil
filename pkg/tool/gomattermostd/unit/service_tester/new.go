package service_tester

import (
	"github.com/funtimecoding/soil/pkg/chat/face"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/mock_client"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"path/filepath"
	"testing"
)

func New(
	t *testing.T,
	o ...Option,
) *Tester {
	t.Helper()
	m := mock_client.New("kilo")
	result := &Tester{
		Mattermost: m,
		Reporter:   memory.New(),
		Path:       filepath.Join(t.TempDir(), "mattermost.db"),
		client:     func() face.MattermostClient { return m },
		t:          t,
	}

	for _, f := range o {
		f(result)
	}

	result.option = result.daemonOption()

	return result
}

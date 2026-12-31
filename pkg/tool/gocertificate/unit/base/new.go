package base

import (
	"bytes"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificate/unit/key_sink"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/client"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/client/mock_client"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"testing"
	"time"
)

func New(t *testing.T) *Tester {
	t.Helper()
	d := base.New(t).WithVault(mock_client.New())
	c := client.New(
		locator.New("localhost").Port(d.Served().Port).Insecure(),
		bearer.New(generativeConstant.ModelContextTestToken),
	)
	t.Cleanup(c.Close)

	return &Tester{
		Daemon: d,
		Client: c,
		Key:    key_sink.New(),
		Asked:  &bytes.Buffer{},
		Answer: "y\n",
		Now:    time.Now(),
		t:      t,
	}
}

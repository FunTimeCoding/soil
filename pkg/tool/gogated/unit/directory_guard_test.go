package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/directory/mock_client"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/directory_tester"
	"testing"
)

func TestDirectoryOutageHoldsNextLoginOff(t *testing.T) {
	d := mock_client.New("")
	d.AddEntry("unique-1", "member", "member@example.test", "secret", true)
	d.Failure = directory_tester.Unreachable()
	b := base.New(t, base.WithDirectory(d))

	for range 2 {
		_, e := b.Service().AuthenticateUser(
			t.Context(),
			"member",
			"secret",
			constant.SourceDirectory,
		)
		assert.True(t, unavailable.Is(e))
	}

	assert.Strings(t, []string{"Authenticate member"}, d.Calls())
}

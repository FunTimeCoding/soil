package toolchain

import (
	"github.com/funtimecoding/soil/pkg/assert"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/system/system_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/integration/toolchain/usage_tester"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/unit/base"
	"testing"
	"time"
)

func TestClientAnswersFreshLoadFailureWithoutCapture(t *testing.T) {
	d := usage_tester.New(t).Prepare().Directory
	system_tester.New(t).Write(
		d,
		"pkg/service/broken.go",
		"package service\n\nfunc broken() {\n\tundefinedCall()\n}\n",
	)
	s := base.New(t, base.WithModule("echo", d))
	_, e := s.DaemonClient(generativeConstant.ModelContextTestToken).GetUsage(
		t.Context(),
		&client.GetUsageParams{
			Module:  "echo",
			Package: "example/pkg/service",
			Type:    "Service",
		},
	)
	assert.StringContains(t, "does not load: example/pkg/service", e.Error())
	assert.Count(t, 0, s.Reporter.Events())
}

func TestClientCapturesSettledLoadFailure(t *testing.T) {
	u := usage_tester.New(t)
	d := u.Prepare().Directory
	o := system_tester.New(t)
	o.Write(
		d,
		"pkg/service/broken.go",
		"package service\n\nfunc broken() {\n\tundefinedCall()\n}\n",
	)
	o.AgeTree(d, time.Now().Add(-time.Hour))
	o.AgeTree(u.Replacement(), time.Now().Add(-time.Hour))
	s := base.New(t, base.WithModule("echo", d))
	_, e := s.DaemonClient(generativeConstant.ModelContextTestToken).GetUsage(
		t.Context(),
		&client.GetUsageParams{
			Module:  "echo",
			Package: "example/pkg/service",
			Type:    "Service",
		},
	)
	assert.Error(t, e)
	assert.Count(t, 1, s.Reporter.Events())
}

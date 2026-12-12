package unit

import (
	"errors"
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/unit/base"
	"github.com/luthermonson/go-proxmox"
	"testing"
)

func TestModelContextAnswersRefusedPermissionWithoutCapture(t *testing.T) {
	s := base.New(t)
	s.Alfa().Hypervisor.SetFailure(
		fmt.Errorf(
			"%w: %w",
			forbidden.Format("Permission check failed (/, Sys.Audit)"),
			proxmox.ErrNotAuthorized,
		),
	)
	assert.StringContains(
		t,
		"Permission check failed",
		s.Tools().MustCallToolError(constant.ListNodes, map[string]any{}),
	)
	assert.Count(t, 0, s.Reporter.Events())
}

func TestModelContextCapturesUnclassifiedFailure(t *testing.T) {
	s := base.New(t)
	s.Alfa().Hypervisor.SetFailure(errors.New("hypervisor answered nonsense"))
	assert.StringContains(
		t,
		"hypervisor answered nonsense",
		s.Tools().MustCallToolError(constant.ListNodes, map[string]any{}),
	)
	assert.Count(t, 1, s.Reporter.Events())
}

package classify

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/absent"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/caller_left"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/dropped"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/not_selected"
	"github.com/funtimecoding/soil/pkg/errors/remediable"
	"github.com/funtimecoding/soil/pkg/errors/reported"
	"github.com/funtimecoding/soil/pkg/errors/suspended"
	"github.com/funtimecoding/soil/pkg/errors/timeout"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/unreachable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
)

func Class(e error) string {
	switch {
	case caller_left.Is(e), errors.Interrupted(e):
		return constant.CallerLeftClass
	case suspended.Is(e):
		return constant.SuspendedClass
	case absent.Is(e):
		return constant.AbsentClass
	case remediable.Is(e):
		return constant.RemediableClass
	case reported.Is(e):
		return constant.ReportedClass
	case unavailable.Is(e):
		return constant.UnavailableClass
	case not_configured.Is(e):
		return constant.NotConfiguredClass
	case not_found.Is(e):
		return constant.NotFoundClass
	case ambiguous.Is(e):
		return constant.AmbiguousClass
	case not_selected.Is(e):
		return constant.NotSelectedClass
	case conflict.Is(e):
		return constant.ConflictClass
	case forbidden.Is(e):
		return constant.ForbiddenClass
	case validation.Is(e):
		return constant.ValidationClass
	case timeout.Is(e):
		return constant.TimeoutClass
	case dropped.Is(e):
		return constant.DroppedClass
	case unreachable.Is(e):
		return constant.UnreachableClass
	default:
		return ""
	}
}

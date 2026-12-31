package remediation_concern

import (
	"github.com/funtimecoding/soil/pkg/service_concern/concern_tracker"
	"github.com/funtimecoding/soil/pkg/service_concern/start_time_store"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/remediation"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/system"
	"time"
)

func New(
	r *remediation.Service,
	y *system.Service,
	s *start_time_store.Store,
	clock func() time.Time,
	page string,
) *Service {
	if page != "" {
		page = join.Empty(page, constant.RemediationPath)
	}

	return &Service{
		remediation:    r,
		system:         y,
		startTimeStore: s,
		clock:          clock,
		page:           page,
		concernTracker: concern_tracker.New(
			clock,
			page,
			concern_tracker.WithKind(
				constant.OverdueReboot,
				constant.RemediationConcernAge,
			),
			concern_tracker.WithKind(
				constant.OverdueUpgrade,
				constant.RemediationConcernAge,
			),
		),
	}
}

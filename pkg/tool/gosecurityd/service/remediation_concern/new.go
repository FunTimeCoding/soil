package remediation_concern

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/remediation"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/system"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/store"
	"time"
)

func New(
	r *remediation.Service,
	y *system.Service,
	s *store.Store,
	clock func() time.Time,
	page string,
) *Service {
	result := &Service{
		remediation: r,
		system:      y,
		store:       s,
		clock:       clock,
		reason:      constant.RemediationUnread,
		unread:      true,
	}

	if page != "" {
		result.page = join.Empty(page, constant.RemediationPath)
	}

	return result
}

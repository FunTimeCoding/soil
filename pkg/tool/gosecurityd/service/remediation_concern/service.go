package remediation_concern

import (
	"github.com/funtimecoding/soil/pkg/service_concern/concern_tracker"
	"github.com/funtimecoding/soil/pkg/service_concern/start_time_store"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/remediation"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/system"
	"time"
)

type Service struct {
	remediation    *remediation.Service
	system         *system.Service
	startTimeStore *start_time_store.Store
	clock          func() time.Time
	page           string
	concernTracker *concern_tracker.Tracker
}

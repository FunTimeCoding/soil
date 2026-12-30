package daemon

import (
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/peer"
	provision "github.com/funtimecoding/soil/pkg/provision/face"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/server"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/debian"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/feed"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/flag"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/remediation"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/remediation_concern"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/score"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/system"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/vulnerability"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/web"
	"github.com/funtimecoding/soil/pkg/vulnerability/face"
	"gorm.io/gorm"
	"sync"
)

type Daemon struct {
	database         *gorm.DB
	nationalDatabase face.NationalDatabase
	nationalGuard    *peer.Guard
	securityTracker  face.SecurityTracker
	trackerGuard     *peer.Guard
	extendedTracker  face.SecurityTracker
	extendedGuard    *peer.Guard
	vulnerability    *vulnerability.Service
	debian           *debian.Service
	flag             *flag.Service
	system           *system.Service
	score            *score.Service
	remediation      *remediation.Service
	concern          *remediation_concern.Service
	modelContext     *model_context.Server
	web              *web.Server
	clock            *operation_clock.Clock
	scoreClock       *operation_clock.Clock
	concernClock     *operation_clock.Clock
	ansible          provision.Client
	ansibleGuard     *peer.Guard
	feed             *feed.Service
	feedClock        *operation_clock.Clock
	closeOnce        sync.Once
	server           *server.Server
}

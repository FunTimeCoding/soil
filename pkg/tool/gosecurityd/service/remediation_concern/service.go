package remediation_concern

import (
	"github.com/funtimecoding/soil/pkg/service_concern/concern"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/remediation"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/service/system"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/store"
	"sync"
	"time"
)

type Service struct {
	remediation  *remediation.Service
	system       *system.Service
	store        *store.Store
	clock        func() time.Time
	page         string
	mutex        sync.RWMutex
	openConcerns []*concern.Concern
	reason       string
	unread       bool
}

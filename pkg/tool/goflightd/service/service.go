package service

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/face"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/store"
	"sync"
	"time"
)

type Service struct {
	mutex     sync.Mutex
	store     *store.Store
	logger    *logger.Logger
	retention time.Duration
	clock     func() time.Time
	bluetooth face.BluetoothProfiler
	wireless  face.WirelessDiagnostics
	logs      face.LogStream
	last      map[string]string
}

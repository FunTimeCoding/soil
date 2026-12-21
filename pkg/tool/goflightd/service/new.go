package service

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/face"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/store"
	"time"
)

func New(
	s *store.Store,
	l *logger.Logger,
	retention time.Duration,
	clock func() time.Time,
	bluetooth face.BluetoothProfiler,
	wireless face.WirelessDiagnostics,
	logs face.LogStream,
) *Service {
	return &Service{
		store:     s,
		logger:    l,
		retention: retention,
		clock:     clock,
		bluetooth: bluetooth,
		wireless:  wireless,
		logs:      logs,
		last:      make(map[string]string),
	}
}

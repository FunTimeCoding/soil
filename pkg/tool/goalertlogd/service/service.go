package service

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/reader"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/recorder"
	prometheus "github.com/funtimecoding/soil/pkg/prometheus/face"
	"sync/atomic"
	"time"
)

type Service struct {
	recorder     *recorder.Recorder
	reader       *reader.Reader
	alertmanager prometheus.AlertmanagerClient
	guard        *peer.Guard
	clock        func() time.Time
	notifier     face.EventNotifier
	lastPoll     atomic.Value
}

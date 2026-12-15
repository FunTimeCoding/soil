package overview

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/recorder"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/alert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/log"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/metric"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/overview"
	"sync"
	"time"
)

type Service struct {
	alert     *alert.Service
	metric    *metric.Service
	log       *log.Service
	instances []string
	ruling    []string
	notifier  face.EventNotifier
	recorder  *recorder.Recorder
	clock     func() time.Time
	mutex     sync.Mutex
	current   *overview.Overview
	lastRead  time.Time
}

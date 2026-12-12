package overview

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/alert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/overview"
	"sync"
)

type Service struct {
	alert     *alert.Service
	instances []string
	notifier  face.EventNotifier
	mutex     sync.Mutex
	current   *overview.Overview
}

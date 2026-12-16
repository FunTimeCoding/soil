package worker

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/collector"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/sample"
	"github.com/funtimecoding/soil/pkg/worker"
)

type Worker struct {
	refresh   func(context.Context) []*sample.Sample
	collector *collector.Collector
	log       *logger.Logger
	reporter  face.Reporter
	clock     *worker.Worker
}

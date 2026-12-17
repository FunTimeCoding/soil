package notify

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/prometheus"
	"github.com/funtimecoding/soil/pkg/tool/common"
)

func Notify(x context.Context) {
	c := common.Alertmanager()
	defer c.Close()
	p := prometheus.NewEnvironment()
	defer p.Close()
	s := &State{}
	stop := make(chan struct{})
	go worker(x, stop, c, p, s)
	<-x.Done()
	close(stop)
	console.Line("Stop")
}

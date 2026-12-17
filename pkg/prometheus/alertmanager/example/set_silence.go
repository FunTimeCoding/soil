package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/tool/common"
)

func SetSilence(x context.Context) {
	c := common.Alertmanager()
	defer c.Close()
	p := prometheus.NewEnvironment()
	defer p.Close()
	c.MustSimpleSilence(x, constant.NodeNotReady, p.MustRules(x))
}

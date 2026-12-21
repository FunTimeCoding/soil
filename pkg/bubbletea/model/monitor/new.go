package monitor

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/bubbletea/model/monitor/claim"
	"github.com/funtimecoding/soil/pkg/bubbletea/model/monitor/claim/message"
	"github.com/funtimecoding/soil/pkg/bubbletea/table/item"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	monitorConstant "github.com/funtimecoding/soil/pkg/monitor/constant"
	"github.com/funtimecoding/soil/pkg/peer/connection_supervisor"
	gomonitordConstant "github.com/funtimecoding/soil/pkg/tool/gomonitord/constant"
	gomonitordFace "github.com/funtimecoding/soil/pkg/tool/gomonitord/face"
)

func New(
	x context.Context,
	connect bool,
	auto bool,
	m gomonitordFace.Client,
	collectors []string,
	user string,
	hostname string,
	r face.Reporter,
) *Model {
	result := &Model{
		table:      item.New(connect),
		connect:    connect,
		claims:     map[string][]string{},
		user:       user,
		hostname:   hostname,
		auto:       auto,
		collectors: collectors,
		context:    x,
	}
	result.owner = fmt.Sprintf(
		monitorConstant.OwnerFormat,
		result.user,
		result.hostname,
	)

	if !connect {
		return result
	}

	if m == nil {
		result.notice = fmt.Sprintf(
			"%s is not set - claims are off",
			gomonitordConstant.TokenEnvironment,
		)

		return result
	}

	result.monitor = m
	result.updates = make(chan message.Message, 1)
	c := claim.New(result.monitor, result.updates)
	result.supervisor = connection_supervisor.New(
		gomonitordConstant.Identity.Name(),
		c,
		logger.New(x),
		r,
	).WithReport(c.Crossed, c.Refused)

	return result
}

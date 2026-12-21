package monitor

import (
	"charm.land/bubbles/v2/table"
	"context"
	"github.com/funtimecoding/soil/pkg/bubbletea/model/monitor/claim/message"
	"github.com/funtimecoding/soil/pkg/bubbletea/model/monitor/toast"
	"github.com/funtimecoding/soil/pkg/bubbletea/types/modal"
	"github.com/funtimecoding/soil/pkg/monitor/item"
	"github.com/funtimecoding/soil/pkg/peer/connection_supervisor"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/face"
	"time"
)

type Model struct {
	width          int
	height         int
	auto           bool
	collectors     []string
	topBar         string
	table          *table.Model
	items          []*item.Item
	bottomBar      string
	second         int
	connect        bool
	monitor        face.Client
	supervisor     *connection_supervisor.Supervisor
	updates        chan message.Message
	claims         map[string][]string
	claimError     error
	owner          string
	notice         string
	user           string
	hostname       string
	toast          []*toast.Toast
	nextToast      int
	initialResized bool
	modal          *modal.Modal
	lastFetch      time.Time
	context        context.Context
}

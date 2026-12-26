package mock_client

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/notify_call"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/pulse_call"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/stream_event"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/target"
	"sync"
)

type Client struct {
	mutex          sync.Mutex
	sessions       []*target.Target
	events         chan *stream_event.Event
	readHook       func()
	notes          []*notify_call.Call
	Pulses         []*pulse_call.Call
	Resolved       map[string]string
	Roster         []client.RosterEntry
	Matches        []client.ResolveMatch
	Messages       []client.SessionMessage
	SessionDetails []client.SessionDetail
	ToolCalls      map[string][]client.ToolCallEntry
	WindowBlocks   []client.WindowBlock
	ToolContext    []client.ToolContextResult
	Searches       map[string]*client.SearchResponse
	UsageMissing   bool
	Failure        error
	failures       map[string]error
	ReleaseFailure error
	Closed         int
}

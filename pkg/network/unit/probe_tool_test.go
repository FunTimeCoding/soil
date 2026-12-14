package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/network/constant"
	"github.com/funtimecoding/soil/pkg/network/probe_tool/argument"
	"github.com/funtimecoding/soil/pkg/network/unit/name_server"
	"github.com/funtimecoding/soil/pkg/network/unit/probe_tester"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"slices"
	"testing"
)

func TestProbeToolRegistersFourTools(t *testing.T) {
	s := server.NewMCPServer("test", "0")
	defer errors.PanicClose(s)
	probe_tester.New(t).Tool().Register(s)
	var names []string

	for name := range s.ListTools() {
		names = append(names, name)
	}

	slices.Sort(names)
	assert.Strings(t, []string{"connect", "ping", "resolve", "route"}, names)
}

func TestProbeToolResolveDefaultsToAddress(t *testing.T) {
	s := name_server.New(t)
	r, e := probe_tester.New(t).Tool().Resolve(
		t.Context(),
		mcp.CallToolRequest{},
		argument.Resolve{Name: constant.FixtureDomainName, Server: s.Address()},
	)
	assert.FatalOnError(t, e)
	assert.False(t, r.IsError)
	text := r.Content[0].(mcp.TextContent).Text
	assert.StringContains(t, `"kind": "A"`, text)
	assert.StringContains(t, `"192.0.2.7"`, text)
}

func TestProbeToolConnectTakesPortNumber(t *testing.T) {
	probe := probe_tester.New(t)
	r, e := probe.Tool().Connect(
		t.Context(),
		mcp.CallToolRequest{},
		argument.Connect{
			Host: constant.LocalhostAddressString,
			Port: float64(probe.OpenPort()),
		},
	)
	assert.FatalOnError(t, e)
	assert.StringContains(
		t,
		`"state": "open"`,
		r.Content[0].(mcp.TextContent).Text,
	)
}

func TestProbeToolPingCountRefusedAsToolError(t *testing.T) {
	count := 11.0
	r, e := probe_tester.New(t).Tool().Ping(
		t.Context(),
		mcp.CallToolRequest{},
		argument.Ping{Host: constant.LocalhostAddressString, Count: &count},
	)
	assert.FatalOnError(t, e)
	assert.True(t, r.IsError)
	assert.StringContains(t, "count 11", r.Content[0].(mcp.TextContent).Text)
}

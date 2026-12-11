package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/unit/command_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"testing"
)

func TestDashboardListPrintsDashboards(t *testing.T) {
	o := command_tester.New(t)
	o.Observe.Dashboards = []client.Dashboard{
		{Identifier: "alfa", Title: "Alfa"},
	}
	output, failure, code := o.Run(constant.DashboardUsage, soil.List)
	assert.StringContains(t, `"identifier":"alfa"`, output)
	assert.String(t, "", failure)
	assert.Integer(t, 0, code)
	assert.Integer(t, 1, o.Observe.Closed)
}

func TestDashboardInstanceReachesClient(t *testing.T) {
	o := command_tester.New(t)
	o.Run(constant.DashboardUsage, "--instance", "bravo", soil.Get, "charlie")
	assert.Strings(t, []string{"bravo"}, o.Observe.Instances)
	assert.Strings(t, []string{"charlie"}, o.Observe.Asked)
}

func TestDashboardQueriesAskForIdentifier(t *testing.T) {
	o := command_tester.New(t)
	_, _, code := o.Run(constant.DashboardUsage, "queries", "delta")
	assert.Integer(t, 0, code)
	assert.Strings(t, []string{"delta"}, o.Observe.Asked)
}

func TestDashboardExportPrintsFileAndDropped(t *testing.T) {
	o := command_tester.New(t)
	o.Observe.Exported = client.Export{
		File:    "title: Echo\n",
		Dropped: []string{"foxtrot: kind gauge not in the format"},
	}
	output, failure, code := o.Run(constant.DashboardUsage, "export", "echo")
	assert.String(t, "title: Echo\n", output)
	assert.String(t, "foxtrot: kind gauge not in the format\n", failure)
	assert.Integer(t, 0, code)
}

func TestDashboardFailureGoesToFailureAndExitsOne(t *testing.T) {
	o := command_tester.New(t)
	o.Observe.Failure = errors.New("golf")
	output, failure, code := o.Run(constant.DashboardUsage, soil.List)
	assert.String(t, "", output)
	assert.StringContains(t, "golf", failure)
	assert.Integer(t, 1, code)
}

func TestDashboardExportFailureExitsOne(t *testing.T) {
	o := command_tester.New(t)
	o.Observe.Failure = errors.New("hotel")
	output, failure, code := o.Run(constant.DashboardUsage, "export", "india")
	assert.String(t, "", output)
	assert.StringContains(t, "hotel", failure)
	assert.Integer(t, 1, code)
}

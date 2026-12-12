package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserve/unit/command_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"testing"
)

func TestSilenceShowsActiveWithMatchingCount(t *testing.T) {
	o := command_tester.New(t)
	o.Observe.Silences.Silences = []client.Silence{
		{Identifier: "papa", Rule: "Quebec", State: "active", Matching: 2},
		{Identifier: "romeo", Rule: "Sierra", State: "active", Permanent: true},
		{Identifier: "tango", Rule: "Uniform", State: "expired"},
	}
	output, _, code := o.Run(constant.SilenceUsage)
	assert.Integer(t, 0, code)
	assert.StringContains(t, "Quebec", output)
	assert.StringContains(t, "Matching: 2", output)
	assert.StringNotContains(t, "Sierra", output)
	assert.StringNotContains(t, "Uniform", output)
}

func TestSilenceAllShowsPermanentAndExpired(t *testing.T) {
	o := command_tester.New(t)
	o.Observe.Silences.Silences = []client.Silence{
		{Identifier: "romeo", Rule: "Sierra", State: "active", Permanent: true},
		{Identifier: "tango", Rule: "Uniform", State: "expired"},
	}
	output, _, _ := o.Run(constant.SilenceUsage, "--all")
	assert.StringContains(t, "Sierra", output)
	assert.StringContains(t, "Uniform", output)
}

func TestSilenceWithoutRelevantCountsTotal(t *testing.T) {
	o := command_tester.New(t)
	o.Observe.Silences.Silences = []client.Silence{
		{Identifier: "tango", Rule: "Uniform", State: "expired"},
	}
	output, _, _ := o.Run(constant.SilenceUsage)
	assert.StringContains(t, "No relevant silences, 1 in total", output)
}

func TestSilenceSetPostsRuleAndDuration(t *testing.T) {
	o := command_tester.New(t)
	output, _, code := o.Run(
		constant.SilenceUsage,
		"--set",
		"Victor",
		"--duration",
		"1h",
		"--instance",
		"whiskey",
	)
	assert.Integer(t, 0, code)
	assert.StringContains(t, "Set: Victor", output)
	assert.Count(t, 1, o.Observe.Posted)
	assert.String(t, "Victor", o.Observe.Posted[0].Alert)
	assert.FatalNotNil(t, o.Observe.Posted[0].Duration)
	assert.String(t, "1h0m0s", *o.Observe.Posted[0].Duration)
	assert.Strings(t, []string{"whiskey"}, o.Observe.Instances)
}

func TestSilenceAcknowledgementCommentHidden(t *testing.T) {
	o := command_tester.New(t)
	o.Observe.Silences.Silences = []client.Silence{
		{Identifier: "papa", Rule: "Quebec", State: "active", Comment: "ACK"},
		{Identifier: "romeo", Rule: "Sierra", State: "active", Comment: "xray"},
	}
	output, _, _ := o.Run(constant.SilenceUsage)
	assert.StringNotContains(t, "ACK", output)
	assert.StringContains(t, "xray", output)
}

func TestSilenceNotationKeepsMonitorIdentifier(t *testing.T) {
	o := command_tester.New(t)
	o.Observe.Silences.Silences = []client.Silence{
		{Identifier: "papa", Rule: "Quebec", State: "active"},
	}
	output, _, code := o.Run(constant.SilenceUsage, "--notation")
	assert.Integer(t, 0, code)
	assert.StringContains(t, `"silence-papa"`, output)
}

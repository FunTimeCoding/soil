package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/goatlassian/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlassian/unit/command_tester"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/client"
	"testing"
)

func TestWriteWithoutResultPrintsNothingOnSuccess(t *testing.T) {
	for _, arguments := range command_tester.Writes() {
		c := mock_client.New(t)
		var output, failure string
		var code int
		stray := assert.Capture(
			t,
			func() {
				output, failure, code = command_tester.Run(
					t,
					c,
					arguments...,
				)
			},
		)
		assert.Integer(t, 0, code)
		assert.String(t, "", output)
		assert.String(t, "", failure)
		assert.String(t, "", stray)
		c.Close()
	}
}

func TestFailedWriteExitsWithItsMessage(t *testing.T) {
	for _, arguments := range command_tester.Writes() {
		c := mock_client.New(t)
		c.Failure = errors.New("foxtrot")
		_, failure, code := command_tester.Run(t, c, arguments...)
		assert.Integer(t, 1, code)
		assert.StringContains(t, "foxtrot", failure)
		c.Close()
	}
}

func TestSearchIssuesEmitsIssues(t *testing.T) {
	c := mock_client.New(t)
	c.Found = []*client.JiraIssue{{Key: "ALFA-1"}}
	output, _, code := command_tester.Run(
		t,
		c,
		constant.JiraUsage,
		"search-issues",
		"bravo",
	)
	assert.Integer(t, 0, code)
	var found []client.JiraIssue
	notation.MustDecode(output, &found, false)
	assert.Count(t, 1, found)
	assert.String(t, "ALFA-1", found[0].Key)
}

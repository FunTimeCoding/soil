package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/event_writer"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/event_line"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/task_result"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/unit/event_store_tester"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/unit/service_tester"
	"testing"
)

func TestPlaybookRunStoresEveryEventLine(t *testing.T) {
	o := service_tester.New(
		t,
		nil,
		service_tester.WithEvents(constant.FixtureRunEvents),
	)
	o.Service()
	r := o.WaitForRun()
	lines := o.StoredLines(r.Identifier)
	assert.Count(t, 24, lines)
	assert.Integer(t, 1, lines[0].Sequence)
	assert.Integer(t, 24, lines[23].Sequence)
	assert.String(t, "", r.Output)
}

func TestPlaybookRunProjectsTaskPerHost(t *testing.T) {
	o := service_tester.New(
		t,
		nil,
		service_tester.WithEvents(constant.FixtureRunEvents),
	)
	o.Service()
	r := o.WaitForRun()
	var actual []string

	for _, v := range o.StoredTasks(r.Identifier) {
		actual = append(
			actual,
			fmt.Sprintf("%s %s %s", v.Task, v.Host, v.Status),
		)
	}

	assert.Count(t, 11, actual)
	assert.String(t, "Bravo command zulu unreachable", actual[1])
	assert.String(t, "Mike ignored alfa ignored", actual[8])
}

func TestPlaybookRunUsesEventCallback(t *testing.T) {
	o := service_tester.New(t, nil)
	o.Service()
	o.WaitForRun()
	callback, okay := o.Captured(constant.FixtureCallback)
	assert.True(t, okay)
	assert.String(t, "goansibled_jsonl", callback)
}

func TestEventWriterJoinsLineSplitAcrossWrites(t *testing.T) {
	o := event_store_tester.New(t)
	run := o.Run()
	w := event_writer.New(o.Events, memory.New(), run)

	for _, chunk := range []string{
		"{\"_event\": \"v2_playbook_on_play_st",
		"art\", \"play\": {\"name\": \"alfa\"}}\nbra",
		"vo",
	} {
		_, e := w.Write([]byte(chunk))
		assert.FatalOnError(t, e)
	}

	w.Flush()
	assert.Strings(
		t,
		[]string{
			"{\"_event\": \"v2_playbook_on_play_start\", \"play\": {\"name\": \"alfa\"}}",
			"bravo",
		},
		o.Contents(run),
	)
}

func TestEventCleanupDropsLinesOfDeletedRun(t *testing.T) {
	o := event_store_tester.New(t)
	kept := o.Run()
	gone := o.Run()

	for _, r := range []uint{kept, gone} {
		assert.FatalOnError(
			t,
			o.Events.Append(
				event_line.New(r, 1, "alfa"),
				[]*task_result.Result{task_result.Stub()},
			),
		)
	}

	o.DeleteRun(gone)
	o.Events.Cleanup()
	goneTasks, e := o.Events.Tasks(gone)
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{"alfa"}, o.Contents(kept))
	assert.Strings(t, nil, o.Contents(gone))
	assert.Count(t, 0, goneTasks)
}

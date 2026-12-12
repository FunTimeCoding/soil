package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/timeout"
	"github.com/funtimecoding/soil/pkg/proxmox/unit/proxmox_server"
	"testing"
)

func TestTaskStillRunningAtDeadlineIsTimeout(t *testing.T) {
	s := proxmox_server.New(t)
	s.AnswerMessage("/nodes/alfa/status", "200 OK", `{"data":{}}`)
	s.AnswerMessage(
		"/nodes/alfa/qemu/101/status/current",
		"200 OK",
		`{"data":{"vmid":101,"name":"alfa"}}`,
	)
	s.AnswerFor("GET", "/nodes/alfa/qemu/101/config", "200 OK", `{"data":{}}`)
	s.AnswerFor(
		"DELETE",
		"/nodes/alfa/qemu/101",
		"200 OK",
		`{"data":"UPID:alfa:00000001:00000001:00000001:qmdestroy:101:root@pam:"}`,
	)
	s.AnswerMessage(
		"/nodes/alfa/tasks/UPID:alfa:00000001:00000001:00000001:qmdestroy:101:root@pam:/status",
		"200 OK",
		`{"data":{"status":"running"}}`,
	)
	c := s.Client()
	n, e := c.Node(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	m, e := c.Machine(t.Context(), n, 101)
	assert.FatalOnError(t, e)
	task, e := c.DeleteMachine(t.Context(), m, nil)
	assert.FatalOnError(t, e)
	f := c.AwaitTask(t.Context(), task, 1)
	assert.True(t, timeout.Is(f))
	assert.StringContains(t, "still running after 1s", f.Error())
}

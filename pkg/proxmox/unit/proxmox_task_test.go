package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/timeout"
	"github.com/funtimecoding/soil/pkg/proxmox/unit/proxmox_server"
	"testing"
)

func TestTaskStillRunningAtDeadlineIsTimeout(t *testing.T) {
	s := proxmox_server.New(t)
	s.RespondMessage("/nodes/alfa/status", "200 OK", `{"data":{}}`)
	s.RespondMessage(
		"/nodes/alfa/qemu/101/status/current",
		"200 OK",
		`{"data":{"vmid":101,"name":"alfa"}}`,
	)
	s.RespondRequest(
		"GET",
		"/nodes/alfa/qemu/101/config",
		"200 OK",
		`{"data":{}}`,
	)
	s.RespondRequest(
		"DELETE",
		"/nodes/alfa/qemu/101",
		"200 OK",
		`{"data":"UPID:alfa:00000001:00000001:00000001:qmdestroy:101:root@pam:"}`,
	)
	s.RespondMessage(
		"/nodes/alfa/tasks/UPID:alfa:00000001:00000001:00000001:qmdestroy:101:root@pam:/status",
		"200 OK",
		`{"data":{"status":"running"}}`,
	)
	c := s.Client()
	n, e := c.Node(t.Context(), "alfa")
	assert.NoError(t, e)
	m, e := c.Machine(t.Context(), n, 101)
	assert.NoError(t, e)
	task, e := c.DeleteMachine(t.Context(), m, nil)
	assert.NoError(t, e)
	f := c.AwaitTask(t.Context(), task, 1)
	assert.True(t, timeout.Is(f))
	assert.StringContains(t, "still running after 1s", f.Error())
}

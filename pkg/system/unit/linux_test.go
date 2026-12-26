package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/linux/systemd/helper"
	"github.com/funtimecoding/soil/pkg/system/linux/systemd/show"
	"github.com/funtimecoding/soil/pkg/system/linux/systemd/status"
	"github.com/funtimecoding/soil/pkg/system/linux/systemd/unit"
	"testing"
	"time"
)

func TestLinuxConstant(t *testing.T) {
	assert.String(t, "jc", constant.Jc)
}

func TestSystemdConstant(t *testing.T) {
	assert.String(t, "systemctl", constant.SystemdCommand)
}

func TestCommand(t *testing.T) {
	assert.Strings(
		t,
		[]string{
			"systemctl",
			"list-units",
			"--output",
			"json",
			"--state",
			"failed",
		},
		constant.SystemdFailedCommand,
	)
}

func TestParseTimestamp(t *testing.T) {
	assert.Any(
		t,
		time.Unix(1546300800, 0).UTC(),
		helper.ParseTimestamp("Mon 2019-01-01 00:00:00 UTC"),
	)
}

func TestOutputToMap(t *testing.T) {
	assert.Any(
		t,
		map[string]string{"hello": "world"},
		show.Properties("hello=world"),
	)
}

func TestParse(t *testing.T) {
	assert.Any(
		t,
		&status.Result{
			Active:      "active (running)",
			Loaded:      "loaded (/lib/systemd/system/nginx.service; enabled; vendor preset: enabled)",
			MainProcess: "10181",
			Memory:      "88.6M",
		},
		status.Parse(
			`● nginx.service - A high performance web server and a reverse proxy server
   Loaded: loaded (/lib/systemd/system/nginx.service; enabled; vendor preset: enabled)
   Active: active (running) since Wed 2024-11-06 12:43:45 CET; 1 months 6 days ago
     Docs: man:nginx(8)
  Process: 10179 ExecStartPre=/usr/sbin/nginx -t -q -g daemon on; master_process on; (code=exited, status=0/SUCCESS)
  Process: 10180 ExecStart=/usr/sbin/nginx -g daemon on; master_process on; (code=exited, status=0/SUCCESS)
 Main PID: 10181 (nginx)
    Tasks: 13 (limit: 4915)
   Memory: 88.6M
   CGroup: /system.slice/nginx.service
`,
		),
	)
}

func TestParseLine(t *testing.T) {
	assert.Any(
		t,
		&unit.Unit{
			Name:        "smartd.service",
			Load:        "loaded",
			Active:      "failed",
			Sub:         "failed",
			Description: "Self Monitoring and Reporting Technology (SMART) Daemon",
		},
		unit.ParseLine(
			"smartd.service loaded failed failed Self Monitoring and Reporting Technology (SMART) Daemon",
		),
	)
}

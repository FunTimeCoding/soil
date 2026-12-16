package constant

const (
	Jc  = "jc"
	Awk = "awk"

	SystemdCommand   = "systemctl"
	SystemdListUnits = "list-units"
	SystemdStatus    = "status"
	SystemdShow      = "show"

	SystemdNoLegend = "--no-legend"

	SystemdAll   = "--all"
	SystemdFull  = "--full"
	SystemdPlain = "--plain"

	SystemdState    = "--state"
	SystemdNotFound = "not-found"

	SystemdType    = "--type"
	SystemdService = "service"

	SystemdOutput   = "--output"
	SystemdNotation = "json"

	SystemdDateTime               = "Mon 2006-01-02 15:04:05 MST"
	SystemdActiveState            = "active"
	SystemdFailedState            = "failed"
	SystemdRunningSubState        = "running"
	SystemdFailedSubState         = "failed"
	SystemdActiveEnterTimestamp   = "ActiveEnterTimestamp"
	SystemdExecMainStartTimestamp = "ExecMainStartTimestamp"
	SystemdExecMainExitTimestamp  = "ExecMainExitTimestamp"

	SystemdActiveStateProperty = "ActiveState"
	SystemdSubStateProperty    = "SubState"
	SystemdLoadStateProperty   = "LoadState"
	SystemdResultProperty      = "Result"

	SystemdUnixTimestamp = "--timestamp=unix"
	SystemdUnixPrefix    = "@"
)

var (
	SystemdFailedCommand = []string{
		SystemdCommand,
		SystemdListUnits,
		SystemdOutput,
		SystemdNotation,
		SystemdState,
		SystemdFailedState,
	}
	NetstatCommand = []string{
		"ip",
		"-all",
		"netns",
		"exec",
		"netstat",
		"--program",
		"--listening",
		"--tcp",
		"--numeric",
	}
)

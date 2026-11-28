package constant

import "github.com/funtimecoding/soil/pkg/identity"

var Identity = identity.New(
	"gobserve",
	"Observability checks: Alertmanager alerts and silences, Loki logs",
	"gobserve <command> [flags]",
)

const (
	AlertUsage   = "alert"
	SilenceUsage = "silence"
	LogUsage     = "log [namespace]"
)

const CopyableUsage = "Disable OSC8 links and add a copyable link instead"

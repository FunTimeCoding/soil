package constant

import (
	"github.com/funtimecoding/soil/pkg/identity"
	"time"
)

var Identity = identity.New(
	"goarcdpsd",
	"Sends arcdps logs to goraidd",
	"goarcdpsd [flags]",
)

const (
	LogPathEnvironment = "ARCDPS_LOG_PATH"

	SendClock    = "log_send"
	SendInterval = 5 * time.Minute
	ZipGrace     = 5 * time.Minute
)

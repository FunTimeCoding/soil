package constant

import (
	"github.com/funtimecoding/soil/pkg/identity"
	"time"
)

var Identity = identity.New(
	"gosaltd",
	"Salt highstate runner",
	"gosaltd",
).WithInstructions(
	"Salt highstate runner - trigger highstate on all minions and check results. Call sync to pull latest code. Use trigger with update and synchronous flags for single-call deploy. Runs execute asynchronously by default; use runs and run tools to poll for completion and read output. Use execute to start any salt function on a target and job to read each minion's result; jobs lists what the master remembers.",
)

const (
	Trigger     = "trigger"
	Sync        = "sync"
	Runs        = "runs"
	Run         = "run"
	Minions     = "minions"
	Keys        = "keys"
	Jobs        = "jobs"
	Job         = "job"
	Execute     = "execute"
	Target      = "target"
	Function    = "function"
	Arguments   = "arguments"
	Update      = "update"
	Synchronous = "synchronous"
	Limit       = "limit"
	Status      = "status"
	Identifier  = "id"

	SaltDirectoryEnvironment = "SALT_DIRECTORY"

	SaltPeer = "salt"

	ConnectRetryInterval = 30 * time.Second
	KeySyncInterval      = 30 * time.Second
)

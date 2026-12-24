package constant

import "time"

const (
	AnsibleInventoryEnvironment = "ANSIBLE_INVENTORY"

	DownstreamContext = "downstream"
	DownstreamChanges = "changes"
	DownstreamHosts   = "hosts"

	HostCreate  = "create"
	HostUpdate  = "update"
	HostReplace = "replace"
	HostDelete  = "delete"

	PackerDirectory       = "packer"
	PackerWebDirectory    = "web"
	PackerOutputDirectory = "output"

	RunnerSyncInterval  = 5 * time.Minute
	RunnerApplyInterval = 30 * time.Minute
	RunnerBranch        = "main"
	RunnerRemoteBranch  = "origin/main"

	RunnerTriggerTimer      = "timer"
	RunnerTriggerManual     = "manual"
	RunnerTriggerDownstream = "downstream"
	RunnerPausedFormat      = "apply loop paused: %s"
	RunnerPauseUnsupported  = "this runner keeps no pause"
	RunnerPauseReason       = "a pause needs a reason"
	RunnerPauseLongest      = 24 * time.Hour
	RunnerPauseTooLong      = "a pause with an end lasts at most %s - leave the end out for a longer one"
	RunnerPauseExpired      = "a pause cannot end in the past"

	RunnerStatus = "status"
	RunnerLocal  = "local"
	RunnerRemote = "remote"
	RunnerPath   = "path"

	RunnerIndexLock = ".git/index.lock"

	RunnerQuarantineSuffix    = ".quarantine."
	RunnerQuarantineFormat    = "20060102T150405Z"
	RunnerQuarantineRetention = 7 * 24 * time.Hour

	RunnerHealThreshold = 3
	RunnerStagePattern  = "provision-clone-"
	RunnerStageSuffix   = ".stage"

	RunnerCopyModesEnvironment      = "COPY_MODES"
	RunnerCopyModesUsage            = "Set each installed clone entry to its mode in the local clone"
	RunnerRepositoryEnvironment     = "REPOSITORY"
	RunnerRepositoryUsage           = "Git repository URL"
	RunnerCloneDirectoryEnvironment = "CLONE_DIRECTORY"
	RunnerCloneDirectoryUsage       = "Local repository directory"

	RunnerConsecutive      = "consecutive"
	RunnerError            = "error"
	RunnerStderr           = "stderr"
	RunnerStopped          = "runner stopped"
	RunnerSourceField      = "source"
	RunnerPauseReasonField = "reason"

	HostCommandMissing = "this daemon runs no host commands"
	HostUnreachable    = "unreachable"

	SaltHostEnvironment           = "SALT_HOST"
	SaltPortEnvironment           = "SALT_PORT"
	SaltUserEnvironment           = "SALT_USER"
	SaltPasswordEnvironment       = "SALT_PASSWORD"
	SaltAuthenticationEnvironment = "SALT_AUTHENTICATION"
	SaltInsecureEnvironment       = "SALT_INSECURE"

	SaltRun       = "cmd.run"
	SaltHighstate = "state.highstate"

	SaltTokenHeader = "X-Auth-Token"

	SaltLoginPath   = "login"
	SaltKeysPath    = "keys"
	SaltMinionsPath = "minions"
	SaltJobsPath    = "jobs"

	SaltLocalClient      = "local"
	SaltLocalAsyncClient = "local_async"
	SaltWheelClient      = "wheel"

	SaltGlobTarget = "glob"

	SaltKeyAccept = "key.accept"
	SaltKeyDelete = "key.delete"

	StoreStatusRunning = "running"
	StoreStatusSuccess = "success"
	StoreStatusError   = "error"
	StoreStatusPaused  = "paused"
	StoreAbandoned     = "abandoned: the daemon stopped before the run finished"
	StoreRetentionDays = 14
	StoreRetentionAge  = StoreRetentionDays * 24 * time.Hour
)

const (
	DownstreamNameless = "downstream instance without a name"
	DownstreamHostless = "downstream instance %s without a host"
)

const (
	PausedMetric     = "provision_paused"
	PausedHelp       = "1 while the apply loop is paused: no timed or downstream apply runs"
	PauseStartMetric = "provision_paused_since_timestamp_seconds"
	PauseStartHelp   = "Unix time the current pause began"
	PauseEndMetric   = "provision_pause_until_timestamp_seconds"
	PauseEndHelp     = "Unix time the current pause lifts itself, present only for a pause with an end"
)

const (
	StatusTool       = "status"
	PauseTool        = "pause"
	ResumeTool       = "resume"
	PauseReason      = "reason"
	PauseEnd         = "until"
	StatusToolUsage  = "Where the apply loop stands: its pause, the commit the clone is on, the last run, and whether a run is in flight or a trigger waits."
	PauseToolUsage   = "Pause the apply loop: no timed, sync or downstream apply runs until resumed or until the end. A manual trigger still runs, so a change can be tried by hand first."
	PauseReasonUsage = "Why the loop is paused, shown in status, runs and the held runs."
	PauseEndUsage    = "RFC 3339 time the pause lifts itself, at most a day away. Omit for a pause held until resumed - an open-ended pause alerts after 4 hours."
	ResumeToolUsage  = "Lift the pause and apply at once."
	PauseLifted      = "pause lifted, applying"
	PauseEndInvalid  = "until %q is no RFC 3339 time"
)

const (
	LastSuccessMetric = "provision_last_success_timestamp_seconds"
	LastSuccessHelp   = "Unix time a scope the loop runs last applied successfully, 0 when no success is kept"
	LastSuccessWait   = 5 * time.Second
	ScopeLabel        = "scope"
	ScopeColumn       = "scope"
)

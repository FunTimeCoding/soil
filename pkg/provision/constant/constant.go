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

	RunnerTriggerTimer  = "timer"
	RunnerTriggerManual = "manual"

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

	RunnerConsecutive = "consecutive"
	RunnerError       = "error"
	RunnerStderr      = "stderr"
	RunnerStopped     = "runner stopped"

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
	StoreAbandoned     = "abandoned: the daemon stopped before the run finished"
	StoreRetentionDays = 14
	StoreRetentionAge  = StoreRetentionDays * 24 * time.Hour
)

const (
	DownstreamNameless = "downstream instance without a name"
	DownstreamHostless = "downstream instance %s without a host"
)

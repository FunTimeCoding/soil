package constant

import "github.com/funtimecoding/soil/pkg/identity"

var Identity = identity.New(
	"goansibled",
	"Ansible playbook runner",
	"goansibled",
).WithInstructions(
	"Ansible playbook runner - trigger runs and check results. Call sync to pull latest code. Use trigger with update and synchronous flags for single-call deploy. Runs execute asynchronously by default; use runs and run tools to poll for completion and read output.",
)

const (
	Playbooks   = "playbooks"
	Trigger     = "trigger"
	Sync        = "sync"
	Runs        = "runs"
	Run         = "run"
	Playbook    = "playbook"
	Update      = "update"
	Synchronous = "synchronous"
	Limit       = "limit"
	Status      = "status"
	Identifier  = "id"

	AnsibleDirectoryEnvironment = "ANSIBLE_DIRECTORY"
	AnsiblePlaybookEnvironment  = "ANSIBLE_PLAYBOOK"
	AnsibleSiteEnvironment      = "ANSIBLE_SITE"
	AnsibleTenantEnvironment    = "ANSIBLE_TENANT"
	PlaybookUsage               = "Comma-separated playbook paths relative to the ansible directory"

	Command          = "ansible-playbook"
	InventoryFlag    = "-i"
	StaticInventory  = "/etc/ansible/hosts"
	InventoryPattern = "goansibled-inventory-*"
	InventoryFile    = "netbox.yaml"
	InventoryScope   = "inventory"
	InventoryPeer    = "inventory"
	LimitFlag        = "--limit"
)

const (
	HostCommand          = "host_command"
	HostCommandParameter = "command"
	HostCommandHost      = "host"
	HostCommandKind      = "host command"
	HostCommandFile      = "host-command.yaml"
	HostCommandProgram   = "ansible"
	HostCommandPattern   = "%s:&%s"
	HostCommandForeign   = "host %s is not in group %s"
	ListHostsFailed      = "list hosts: %w: %s"
	ListHostsFlag        = "--list-hosts"

	CallbackEnvironment     = "ANSIBLE_STDOUT_CALLBACK"
	LoadCallbackEnvironment = "ANSIBLE_LOAD_CALLBACK_PLUGINS"
	LoadCallback            = "1"
	ModuleFlag              = "-m"
	ArgumentFlag            = "-a"
)

const (
	EventCallback = "goansibled_jsonl"

	EventPlayStart         = "v2_playbook_on_play_start"
	EventTaskStart         = "v2_playbook_on_task_start"
	EventNotifiedTaskStart = "v2_playbook_on_handler_task_start"
	EventRunnerOkay        = "v2_runner_on_ok"
	EventRunnerFailed      = "v2_runner_on_failed"
	EventRunnerSkipped     = "v2_runner_on_skipped"
	EventRunnerUnreachable = "v2_runner_on_unreachable"
	EventStats             = "v2_playbook_on_stats"

	TaskStatusOkay        = "ok"
	TaskStatusChanged     = "changed"
	TaskStatusFailed      = "failed"
	TaskStatusIgnored     = "ignored"
	TaskStatusSkipped     = "skipped"
	TaskStatusUnreachable = "unreachable"
)

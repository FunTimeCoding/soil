package constant

import (
	"github.com/funtimecoding/soil/pkg/identity"
	"github.com/funtimecoding/soil/pkg/identity/paragraph"
	inventoryConstant "github.com/funtimecoding/soil/pkg/inventory/constant"
	"time"
)

const (
	PollInterval       = time.Minute
	ActivePollInterval = 10 * time.Second
)

const InstancePeer = "gitlab"
const (
	WatchInterval     = time.Minute
	SweepInterval     = time.Hour
	RosterWindow      = 24 * time.Hour
	SessionNoteWindow = time.Hour
	PendingRetryLimit = 15 * time.Minute
	RosterPeer        = "goclauded"
	CommitPrefix      = 8
)

const (
	ParameterCallsign = "callsign"
	ParameterAlias    = "alias"
	ParameterDelivery = "delivery"
)

const (
	CommentNoun      = "comment"
	ApprovalNoun     = "approval"
	PipelineNoun     = "pipeline"
	PushNoun         = "push"
	StateNoun        = "state change"
	DraftNoun        = "draft change"
	MergeabilityNoun = "mergeability change"
)

var TransientMergeStatus = []string{
	"checking",
	"unchecked",
	"preparing",
	"approvals_syncing",
}

const (
	BoardTitle   = "Pipelines"
	BoardPath    = "/"
	PipelinePath = "/pipeline"
	JobPath      = "/job"
	RetryPath    = "/retry"
	DeletePath   = "/delete"

	SuccessIcon = "/static/gitlab-success.png"
	FailIcon    = "/static/gitlab-fail.png"
	RunningIcon = "/static/gitlab-running.png"
	PendingIcon = "/static/gitlab-pending.png"
	WarningIcon = "/static/gitlab-warning.png"

	RenovatePrefix = "renovate/"

	DetailMark         = "pipeline-detail"
	LogMark            = "log-pane"
	LogClass           = "log-pane"
	ReferenceClass     = "reference"
	ReferenceParameter = "reference"
	StatusParameter    = "status"
	BoardClass         = "board-table"

	BoardEvent    = "board"
	SummaryEvent  = "summary"
	PipelineEvent = "pipeline_strip"
	RequestEvent  = "request"

	RequestTitle = "Merge Requests"
	RequestLimit = 3
)

var Identity = identity.New(
	"gogitlabd",
	"GitLab API bridge",
	"gogitlabd",
).WithInstructions(
	"GitLab API - projects, pipelines, merge requests, commits, CI variables. Projects are referenced by path (owner/repo) or numeric ID.",
	paragraph.New(
		inventoryConstant.MultiInstance,
		inventoryConstant.MultiInstanceInstruction,
	),
)

const (
	GetProject         = "get_project"
	ListProjects       = "list_projects"
	SearchRepositories = "search_repositories"
	GetRepositoryTree  = "get_repository_tree"
	GetFileContents    = "get_file_contents"

	ListPipelines        = "list_pipelines"
	GetPipeline          = "get_pipeline"
	CreatePipeline       = "create_pipeline"
	ListPipelineJobs     = "list_pipeline_jobs"
	GetPipelineJob       = "get_pipeline_job"
	GetPipelineJobOutput = "get_pipeline_job_output"
	RetryPipeline        = "retry_pipeline"
	RetryPipelineJob     = "retry_pipeline_job"
	CancelPipeline       = "cancel_pipeline"
	CancelPipelineJob    = "cancel_pipeline_job"

	ListRegistryRepositories = "list_registry_repositories"
	DeleteRegistryRepository = "delete_registry_repository"

	ListMergeRequests       = "list_merge_requests"
	GetMergeRequest         = "get_merge_request"
	GetMergeRequestDiffs    = "get_merge_request_diffs"
	MergeRequestDiscussions = "mr_discussions"
	CreateMergeRequestNote  = "create_merge_request_note"
	Reply                   = "reply"
	MergeMergeRequest       = "merge_merge_request"
	SubscribeMergeRequest   = "subscribe_merge_request"
	UnsubscribeMergeRequest = "unsubscribe_merge_request"
	ListSubscriptions       = "list_subscriptions"

	ListCommits   = "list_commits"
	GetCommit     = "get_commit"
	GetCommitDiff = "get_commit_diff"

	ListProjectVariables  = "list_project_variables"
	GetProjectVariable    = "get_project_variable"
	CreateProjectVariable = "create_project_variable"
	UpdateProjectVariable = "update_project_variable"
	DeleteProjectVariable = "delete_project_variable"

	CreateBranch = "create_branch"

	SourceLabel          = "source"
	ProjectLabel         = "project"
	ReferenceLabel       = "ref"
	StatusLabel          = "status"
	PipelineStatusMetric = "gitlab_pipeline_status"
	PipelineStatusHelp   = "Latest pipeline status per project and branch (1 per entry)"

	FixtureInstance      = "alfa"
	FixtureOtherInstance = "bravo"
	FixtureProject       = 7
	FixtureMergeLabel    = "delayed-merge"
	FixtureRequest       = 3
	FixtureReference     = "group/app!3"
)

const SubscriptionQueryUnset = "a subscription query names no criterion"

package constant

import (
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	"gitlab.com/gitlab-org/api/client-go/v3"
)

const Base = "/api/v4"
const (
	OpenedState  = "opened"
	PendingState = "pending"
	MergedState  = "merged"
	ClosedState  = "closed"
)

var RequestStates = []string{OpenedState, MergedState, ClosedState}

const AllState = "all"
const (
	UpdatedOrder = "updated_at"
	CreatedOrder = "created_at"
)

const (
	RequestLimit        = 10
	RequestLimitMaximum = 100
)

const (
	NotePageSize  = 100
	NotePageLimit = 5
)

const MockUser = "mockuser"
const (
	DiscussionPattern = "^[0-9a-f]{40}$"
	FixtureDiscussion = "0123456789abcdef0123456789abcdef01234567"
)
const Identifier = "id"
const (
	Ascending  = "asc"
	Descending = "desc"
)

const (
	JobSuccess          = "success"
	JobFail             = "failed"
	JobRunning          = "running"
	JobPending          = "pending"
	JobCreated          = "created"
	JobPreparing        = "preparing"
	JobAwaitingResource = "waiting_for_resource"
	JobCanceled         = "canceled"
	JobSkipped          = "skipped"
	JobManual           = "manual"
)

var DefaultListOptions = gitlab.ListOptions{Page: 0, PerPage: 100}

const (
	HostEnvironment        = "GITLAB_HOST"
	TokenEnvironment       = "GITLAB_TOKEN"
	GroupEnvironment       = "GITLAB_GROUP"
	ProjectEnvironment     = "GITLAB_PROJECT"
	ProjectNameEnvironment = "GITLAB_PROJECT_NAME"

	PublicHost = "gitlab.com"

	PrivateTokenHeader = "Private-Token"
	JobTokenHeader     = "Job-Token"

	LatestSuffix = ":latest"

	PerPage1000 int64 = 1000
	PerPage100  int64 = 100

	TokenHeader = "X-Gitlab-Token" // #nosec G101
)

const (
	CommitTag         = "CI_COMMIT_TAG"
	InterfaceLocator  = "CI_API_V4_URL"
	JobToken          = "CI_JOB_TOKEN" // #nosec G101
	ProjectIdentifier = "CI_PROJECT_ID"
	ProjectNamespace  = "CI_PROJECT_NAMESPACE"
	QualifiedName     = "CI_SERVER_FQDN"
)

var (
	Format      = consoleConstant.ColorFormat.Copy()
	CheckFormat = Format.Copy().Tag(consoleConstant.TagProject)
)

const TraceTimeoutMatch = "ERROR: Job failed (system failure): prepare environment: waiting for pod running: timed out waiting for pod to start."
const RequestOpenAlias = "open"
const ProjectQueryUnset = "a project query names no criterion"

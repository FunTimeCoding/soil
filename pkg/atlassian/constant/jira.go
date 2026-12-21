package constant

import (
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	"regexp"
)

const (
	JiraDefaultProjectKeyEnvironment  = "JIRA_DEFAULT_PROJECT_KEY"
	JiraDefaultProjectNameEnvironment = "JIRA_DEFAULT_PROJECT_NAME"

	JiraClosedStatusEnvironment = "JIRA_CLOSED_STATUS"

	JiraWatchedIssuesEnvironment = "JIRA_WATCHED_ISSUES"

	JiraSignatureHeader = "X-Hub-Signature"

	JiraTestIssueEnvironment = "JIRA_TEST_ISSUE"
	JiraTestFieldEnvironment = "JIRA_TEST_FIELD"

	JiraSearchLimit int = 100

	JiraBasicSearchLimit int = 5000

	JiraIssueCountType = "issueCount"

	JiraAllowedValuesKey = "allowedValues"

	JiraCommentPageSize = 100
	JiraCommentCap      = 20

	JiraBase   = "/rest/api/3"
	JiraIssue  = "/issue"
	JiraSearch = "/search/jql"

	JiraLinkTypes = "rest/api/2/issueLinkType"

	JiraServiceDesk = "/rest/servicedeskapi"
	JiraRequest     = "/request"

	JiraMaximumResultsKey = "maxResults"
	JiraNextPageTokenKey  = "nextPageToken"
	JiraQueryKey          = "jql"
	JiraExpandKey         = "expand"
	JiraAllFields         = "*all"
	JiraKeyField          = "key"
	JiraChangelogExpand   = "changelog"
	JiraTimeFormat        = "2006-01-02T15:04:05.000-0700"

	JiraAssigneeName     = "Assignee"
	JiraAttachmentName   = "Attachment"
	JiraDescriptionName  = "Description"
	JiraIssueTypeName    = "Issue Type"
	JiraLabelsName       = "Labels"
	JiraLinkedIssuesName = "Linked Issues"
	JiraParentName       = "Parent"
	JiraProjectName      = "Project"
	JiraReporterName     = "Reporter"
	JiraSummaryName      = "Summary"
	JiraRankName         = "Rank"
	JiraFlaggedName      = "Flagged"
	JiraTeamName         = "Team"
	JiraDevelopmentName  = "Development"
	JiraParentEpic       = "parentEpic"

	JiraActive = "In Progress"
	JiraClosed = "Closed"

	JiraToDo            = "To Do"
	JiraDone            = "Done"
	ServiceDeskCanceled = "Canceled"
	ServiceDeskClosed   = "Closed"
	ServiceDeskResolved = "Resolved"
)

var (
	JiraFormat      = consoleConstant.ExtendedColorFormat.Copy()
	ServiceDeskDone = []string{ServiceDeskClosed, ServiceDeskResolved}
)

const (
	JiraNoStatus      = "no status"
	JiraNoDescription = "no description"
	JiraNoLink        = "no link"
	JiraNoAge         = "no age"
	JiraNoScore       = "no score"

	JiraBlockerLink = "is blocked by"

	JiraNilValue = "nil value"

	JiraUnknownField = "unknown field"
	JiraUnknownValue = "unknown value"

	JiraDefaultPriority = "Default"

	JiraBugType     = "Bug"
	JiraEpicType    = "Epic"
	JiraStoryType   = "Story"
	JiraTaskType    = "Task"
	JiraSubTaskType = "Sub-task"
)

var JiraKeyMatch = regexp.MustCompile(`[A-Z]+-\d+`)

const (
	JiraSummaryField     = "summary"
	JiraDescriptionField = "description"
)

const JiraUnknown = "unknown"
const (
	JiraBoardQueryUnset = "a board query names no criterion"
	JiraBoardAmbiguous  = "several boards are named %s"
)

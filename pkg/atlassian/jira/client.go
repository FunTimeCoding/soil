package jira

import (
	"github.com/andygrunwald/go-jira"
	"github.com/ctreminiom/go-atlassian/v2/jira/sm"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/basic"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/field_map"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue/issue_enricher"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue/option"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
	"sync"
)

type Client struct {
	client            *jira.Client
	base              *locator.Locator
	locator           string
	user              string
	verbose           bool
	basic             *basic.Client
	service           *sm.Client
	fieldMutex        sync.Mutex
	fieldMap          *field_map.Map
	optionMutex       sync.Mutex
	issueOption       *option.Issue
	enricher          *issue_enricher.Enricher
	closedStatus      []string
	defaultProjectKey string
	watchedIssues     bool
	pool              *pool.Pool
}

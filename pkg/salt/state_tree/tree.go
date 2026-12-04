package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/types/edge"
	"github.com/funtimecoding/soil/pkg/salt/types/evaluation"
	"github.com/funtimecoding/soil/pkg/salt/types/link"
	"github.com/funtimecoding/soil/pkg/salt/types/minion"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
	"github.com/funtimecoding/soil/pkg/salt/types/parse_failure"
	"github.com/funtimecoding/soil/pkg/salt/types/render_coverage"
	"github.com/funtimecoding/soil/pkg/salt/types/top_entry"
	"regexp"
)

type Tree struct {
	directories    []string
	environments   []string
	states         map[string]string
	files          map[string]string
	includes       map[string][]string
	statePattern   map[string][]*regexp.Regexp
	references     map[string][]string
	filePattern    map[string][]*regexp.Regexp
	served         map[string][]string
	cited          []string
	citedPattern   []*regexp.Regexp
	citedFailures  []*parse_failure.Failure
	entries        []*top_entry.Entry
	dead           map[string]bool
	unparsed       map[string]string
	declarations   []*edge.Edge
	requisites     map[string][]*edge.Edge
	minions        []*minion.Minion
	templates      map[string]*node.Node
	edges          map[string][]*edge.Edge
	links          map[string][]*link.Link
	topTemplate    *node.Node
	topRenders     map[*minion.Minion]*evaluation.Evaluation
	renderCoverage *render_coverage.Coverage
}

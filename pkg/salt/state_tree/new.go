package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/types/edge"
	"github.com/funtimecoding/soil/pkg/salt/types/evaluation"
	"github.com/funtimecoding/soil/pkg/salt/types/link"
	"github.com/funtimecoding/soil/pkg/salt/types/minion"
	"github.com/funtimecoding/soil/pkg/salt/types/node"
	"regexp"
)

func New(
	directories []string,
	environments []string,
) *Tree {
	result := &Tree{
		directories:  directories,
		environments: environments,
		states:       map[string]string{},
		files:        map[string]string{},
		includes:     map[string][]string{},
		statePattern: map[string][]*regexp.Regexp{},
		references:   map[string][]string{},
		filePattern:  map[string][]*regexp.Regexp{},
		served:       map[string][]string{},
		dead:         map[string]bool{},
		unparsed:     map[string]string{},
		requisites:   map[string][]*edge.Edge{},
		templates:    map[string]*node.Node{},
		edges:        map[string][]*edge.Edge{},
		links:        map[string][]*link.Link{},
		topRenders:   map[*minion.Minion]*evaluation.Evaluation{},
	}
	result.load()

	return result
}

package overview

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
	"github.com/funtimecoding/soil/pkg/prometheus/rule"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/pending"
)

type Overview struct {
	Alerts                   []*alert.Alert
	Pending                  []*pending.Pending
	Silences                 []*silence.Silence
	Rules                    map[string][]*rule.Rule
	AlertOrigin              map[string]string
	SilenceOrigin            map[string]string
	UnreachableInstances     []string
	UnreachableRuleInstances []string
	Read                     bool
}

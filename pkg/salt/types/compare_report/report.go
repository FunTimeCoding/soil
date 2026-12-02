package compare_report

import (
	"github.com/funtimecoding/soil/pkg/salt/types/dangling"
	"github.com/funtimecoding/soil/pkg/salt/types/orphan_report"
)

type Report struct {
	Clean             bool                   `json:"clean"`
	Before            *orphan_report.Summary `json:"before"`
	After             *orphan_report.Summary `json:"after"`
	DeletedStates     []string               `json:"deleted_states"`
	LostReached       []string               `json:"lost_reached"`
	LostPossible      []string               `json:"lost_possible"`
	NewMissing        []string               `json:"new_missing"`
	NewUnreached      []string               `json:"new_unreached"`
	NewUnreachedFiles []string               `json:"new_unreached_files"`
	NewDanglingStates []*dangling.Dangling   `json:"new_dangling_states"`
	NewDanglingFiles  []*dangling.Dangling   `json:"new_dangling_files"`
}

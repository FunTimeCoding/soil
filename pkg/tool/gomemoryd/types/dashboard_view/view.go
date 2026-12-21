package dashboard_view

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

type View struct {
	Active      int
	Types       map[string]int
	Tags        []*memory_record.TagCount
	Relations   int
	Untyped     int
	Versions    []memory_record.Version
	Impressions []memory_record.Impression
}

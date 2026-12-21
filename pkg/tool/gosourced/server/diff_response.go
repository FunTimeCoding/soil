package server

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/report"
)

func diffResponse(
	r *report.Report,
	includeText bool,
) server.DiffResponse {
	result := server.DiffResponse{
		Counts:         []server.ClassCount{},
		Entries:        []server.Entry{},
		SourceUnparsed: append([]string{}, r.SourceUnparsed...),
		TargetUnparsed: append([]string{}, r.TargetUnparsed...),
		Modules:        []server.ModuleRange{},
	}

	for _, m := range r.Modules {
		result.Modules = append(
			result.Modules,
			server.ModuleRange{Name: m.Name, Source: m.Source, Target: m.Target},
		)
	}

	for _, class := range constant.Classes {
		result.Counts = append(
			result.Counts,
			server.ClassCount{Class: class, Count: r.Count(class)},
		)
	}

	for _, e := range r.Entries {
		if e.Class == constant.ClassUnchanged {
			continue
		}

		v := server.Entry{
			Class:  e.Class,
			Source: location(e.Source),
			Target: location(e.Target),
		}

		if includeText {
			v.Text = entryText(e)
		}

		result.Entries = append(result.Entries, v)
	}

	return result
}

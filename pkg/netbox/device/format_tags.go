package device

import (
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	"github.com/funtimecoding/soil/pkg/console/status/option"
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"slices"
)

func (d *Device) formatTags(f *option.Format) string {
	if len(d.Tags) == 0 {
		return ""
	}

	var filterTags []string

	for _, a := range f.Filters {
		if a.Key == soil.TagKey {
			filterTags = append(filterTags, a.Value)
		}
	}

	var filtered []string

	for _, a := range d.Tags {
		if !slices.Contains(filterTags, a) {
			filtered = append(filtered, a)
		}
	}

	if len(filtered) == 0 {
		return ""
	}

	result := join.Comma(filtered)

	if f.UseColor {
		result = consoleConstant.Yellow("%s", result)
	}

	return result
}

package session_page

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/label"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/label_value"
)

func allowed(labels []label.Label) []string {
	for _, l := range labels {
		if l.Key == constant.AllowLabel {
			return label_value.Parse(l.Value)
		}
	}

	return nil
}

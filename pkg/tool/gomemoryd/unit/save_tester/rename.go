package save_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/save_option"
)

func Rename(
	m *memory_record.Memory,
	name string,
) *save_option.Option {
	o := save_option.New()
	o.Name = name
	o.Content = m.Content
	o.Description = m.Description
	o.Source = "test"

	return o
}

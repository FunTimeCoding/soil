package markup_outline

import "github.com/funtimecoding/soil/pkg/salt/types/outline_entry"

func encloses(
	parent *outline_entry.Entry,
	child *outline_entry.Entry,
) bool {
	if child.Indent > parent.Indent {
		return true
	}

	if child.Indent < parent.Indent {
		return false
	}

	_, childItem := ListValue(child.Content)
	_, parentItem := ListValue(parent.Content)
	_, value, parentKey := MappingKey(parent.Content)

	return childItem && !parentItem && parentKey && value == ""
}

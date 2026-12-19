package resolve

import "golang.org/x/tools/go/packages"

func inWorkspace(m *packages.Module) bool {
	if m == nil {
		return false
	}

	return m.Main || m.Replace != nil && m.Replace.Version == ""
}

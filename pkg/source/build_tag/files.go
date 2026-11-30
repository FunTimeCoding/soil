package build_tag

import "maps"

func Files(directory string) map[string][]string {
	if !memoizing.Load() {
		return scan(directory)
	}

	if cached, okay := discovered.Load(directory); okay {
		return maps.Clone(cached.(map[string][]string))
	}

	result := scan(directory)
	discovered.Store(directory, result)

	return maps.Clone(result)
}

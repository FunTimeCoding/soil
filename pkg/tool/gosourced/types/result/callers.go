package result

type Callers struct {
	Package  string
	Type     string
	Embeds   []string
	Methods  []*CalledMethod
	Uncalled []string
	Unloaded []*ModuleUnloaded
}

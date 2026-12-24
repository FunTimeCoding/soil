package response

type FormulaInstallation struct {
	Version               string              `json:"version"`
	UsedOptions           []any               `json:"used_options"`
	BuiltAsBottle         bool                `json:"built_as_bottle"`
	Poured                bool                `json:"poured_from_bottle"`
	Time                  int                 `json:"time"`
	RuntimeDependencies   []RuntimeDependency `json:"runtime_dependencies"`
	InstalledAsDependency bool                `json:"installed_as_dependency"`
	InstalledExplicitly   bool                `json:"installed_on_request"`
}

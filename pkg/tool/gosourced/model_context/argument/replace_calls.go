package argument

type ReplaceCalls struct {
	PackagePath  string   `json:"package_path"`
	Symbol       string   `json:"symbol"`
	Alternatives []string `json:"alternatives"`
	Scope        []string `json:"scope"`
	Imports      []string `json:"imports"`
	Partial      bool     `json:"partial"`
	DryRun       bool     `json:"dry_run"`
}

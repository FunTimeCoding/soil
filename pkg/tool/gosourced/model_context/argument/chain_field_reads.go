package argument

type ChainFieldReads struct {
	PackagePath string   `json:"package_path"`
	Type        string   `json:"type"`
	Field       string   `json:"field"`
	Method      string   `json:"method"`
	Arguments   []string `json:"arguments"`
	Imports     []string `json:"imports"`
	DryRun      bool     `json:"dry_run"`
}

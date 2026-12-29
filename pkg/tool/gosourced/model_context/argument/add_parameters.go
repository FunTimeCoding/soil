package argument

type AddParameters struct {
	Functions []*AdditionFunction `json:"functions"`
	Imports   []string            `json:"imports"`
	Propagate bool                `json:"propagate"`
	Scope     []string            `json:"scope"`
	DryRun    bool                `json:"dry_run"`
}

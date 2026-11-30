package argument

type MergeMergeRequest struct {
	Project      string `json:"project"`
	MergeRequest int64  `json:"merge_request"`
	Sha          string `json:"sha"`
}

package result

type OversizeSummary struct {
	Files         int `json:"files"`
	Chunks        int `json:"chunks"`
	EmbedOversize int `json:"embed_oversize"`
}

package memory_record

type Impression struct {
	Identifier int64  `json:"identifier"`
	Content    string `json:"content"`
	Source     string `json:"source"`
	CreateTime string `json:"create_time"`
}

package memory_record

type RelationOverview struct {
	SourceIdentifier int64
	SourceName       string
	SourceScope      string
	TargetIdentifier int64
	TargetName       string
	TargetScope      string
	Type             string
	CreateTime       string
}

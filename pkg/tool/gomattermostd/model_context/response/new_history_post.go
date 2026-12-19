package response

func NewHistoryPost(
	identifier string,
	message string,
	createTime string,
) *HistoryPost {
	return &HistoryPost{
		Identifier: identifier,
		Message:    message,
		CreateTime: createTime,
	}
}

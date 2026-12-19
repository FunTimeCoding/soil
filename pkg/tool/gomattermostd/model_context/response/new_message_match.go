package response

func NewMessageMatch(
	identifier string,
	message string,
	createTime string,
) *MessageMatch {
	return &MessageMatch{
		Identifier: identifier,
		Message:    message,
		CreateTime: createTime,
	}
}

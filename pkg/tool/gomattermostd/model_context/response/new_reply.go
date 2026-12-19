package response

func NewReply(
	identifier string,
	message string,
	createTime string,
) *Reply {
	return &Reply{
		Identifier: identifier,
		Message:    message,
		CreateTime: createTime,
	}
}

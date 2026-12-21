package errors

func LogFlush(c Flusher) {
	Log(c.Flush())
}

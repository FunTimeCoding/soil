package constant

const (
	ClaudeProgram           = "claude"
	BashProgram             = "bash"
	ShellEnvironment        = "SHELL"
	PathEnvironment         = "PATH"
	ITermProfileEnvironment = "GOCLAUDE_ITERM_PROFILE"
	ITermProfileFormat      = "\x1b]1337;SetProfile=%s\a"
	ScriptPrefix            = "#!"
	ChannelFlag             = "--dangerously-load-development-channels"
	ChannelServer           = "server:goclaude-channel"
	ResumeShortFlag         = "-r"
	ResumeLongFlag          = "--resume"
	ContinueShortFlag       = "-c"
	ContinueLongFlag        = "--continue"
	PrintShortFlag          = "-p"
	PrintLongFlag           = "--print"
	ClaudeNotFound          = "no claude program on PATH that is not a script"
)

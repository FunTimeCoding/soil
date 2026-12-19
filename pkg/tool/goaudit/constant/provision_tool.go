package constant

import provisionConstant "github.com/funtimecoding/soil/pkg/provision/constant"

const (
	ModelContextPackage = "model_context"
	StatusToolFunction  = "StatusTool"
	PauseToolFunction   = "PauseTool"
	ResumeToolFunction  = "ResumeTool"
)

var ProvisionTools = [][2]string{
	{StatusToolFunction, provisionConstant.StatusTool},
	{PauseToolFunction, provisionConstant.PauseTool},
	{ResumeToolFunction, provisionConstant.ResumeTool},
}

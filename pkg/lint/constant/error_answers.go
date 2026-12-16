package constant

import "regexp"

var CaptureCalls = []string{
	"answerMessage",
	"answer",
	"captureFail",
	"captureDetail",
	"CaptureException",
	"CaptureDetail",
}

var ResponseStatus = regexp.MustCompile(`(\d{3})JSONResponse$`)

const (
	ErrorAnswerKey        = "error_answer"
	ErrorClassSegment     = "/pkg/errors/"
	ErrorClassPredicate   = "Is"
	ErrorsPackage         = "errors"
	AsTypeFunction        = "AsType"
	AsFunction            = "As"
	ResponsePackageSuffix = "/generative/mark/response"
	ResponseFail          = "Fail"
	CaptureFailMethod     = "captureFail"
	ErrorAnswerReference  = "doc/ai/spec/error-handling/README.md, Answering an error"
)

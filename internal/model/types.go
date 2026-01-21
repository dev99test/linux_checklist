package model

type Status string

const (
	StatusPass   Status = "PASS"
	StatusFail   Status = "FAIL"
	StatusManual Status = "MANUAL"
	StatusNA     Status = "NA"
)

type Result struct {
	Code           string `json:"code"`
	Title          string `json:"title"`
	Status         Status `json:"status"`
	Evidence       string `json:"evidence"`
	Recommendation string `json:"recommendation"`
	Source         string `json:"source"`
}

type FixStatus string

const (
	FixStatusFixed        FixStatus = "FIXED"
	FixStatusNotApplied   FixStatus = "NOT_APPLIED"
	FixStatusNotSupported FixStatus = "NOT_SUPPORTED"
	FixStatusError        FixStatus = "ERROR"
)

type FixResult struct {
	Code           string    `json:"code"`
	Status         FixStatus `json:"status"`
	PlannedChanges string    `json:"planned_changes"`
	AppliedChanges string    `json:"applied_changes"`
	Evidence       string    `json:"evidence"`
}

type Context struct {
	Apply bool
}

type Check interface {
	Code() string
	Title() string
	Scan(ctx Context) Result
	Fix(ctx Context) FixResult
}

func NewResult(code, title string, status Status, evidence, recommendation, source string) Result {
	return Result{
		Code:           code,
		Title:          title,
		Status:         status,
		Evidence:       evidence,
		Recommendation: recommendation,
		Source:         source,
	}
}

func FixNotSupported(code, evidence string) FixResult {
	return FixResult{Code: code, Status: FixStatusNotSupported, Evidence: evidence}
}

func FixNotApplied(code, planned string) FixResult {
	return FixResult{Code: code, Status: FixStatusNotApplied, PlannedChanges: planned}
}

func FixApplied(code, applied string) FixResult {
	return FixResult{Code: code, Status: FixStatusFixed, AppliedChanges: applied}
}

func FixError(code, evidence string) FixResult {
	return FixResult{Code: code, Status: FixStatusError, Evidence: evidence}
}

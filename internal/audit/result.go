package audit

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
}

func NewResult(code, title string, status Status, evidence, recommendation string) Result {
	return Result{
		Code:           code,
		Title:          title,
		Status:         status,
		Evidence:       evidence,
		Recommendation: recommendation,
	}
}

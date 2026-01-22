package audit

import "linux_checklist/internal/model"

type Summary struct {
	Pass   int
	Fail   int
	Manual int
	NA     int
}

type Report struct {
	Results []model.Result
	Summary Summary
}

type Engine struct {
	checks []model.Check
}

func New(checks []model.Check) *Engine {
	return &Engine{checks: checks}
}

func (e *Engine) Run(ctx model.Context) Report {
	results := make([]model.Result, 0, len(e.checks))
	summary := Summary{}
	for _, check := range e.checks {
		result := check.Scan(ctx)
		results = append(results, result)
		switch result.Status {
		case model.StatusPass:
			summary.Pass++
		case model.StatusFail:
			summary.Fail++
		case model.StatusManual:
			summary.Manual++
		case model.StatusNA:
			summary.NA++
		}
		if ctx.Apply {
			_ = check.Fix(ctx)
		}
	}
	return Report{Results: results, Summary: summary}
}

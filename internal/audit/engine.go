package audit

import "linux_checklist/internal/checks"

type Summary struct {
	Pass   int
	Fail   int
	Manual int
	NA     int
}

type Report struct {
	Results []Result
	Summary Summary
}

type Check interface {
	Code() string
	Title() string
	Scan(ctx Context) Result
	Fix(ctx Context) FixResult
}

func Run(ctx Context) Report {
	registered := checks.Registry()
	results := make([]Result, 0, len(registered))
	summary := Summary{}
	for _, check := range registered {
		result := check.Scan(ctx)
		results = append(results, result)
		switch result.Status {
		case StatusPass:
			summary.Pass++
		case StatusFail:
			summary.Fail++
		case StatusManual:
			summary.Manual++
		case StatusNA:
			summary.NA++
		}
		if ctx.Apply {
			_ = check.Fix(ctx)
		}
	}
	return Report{Results: results, Summary: summary}
}

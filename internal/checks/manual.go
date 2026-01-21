package checks

import "linux_checklist/internal/audit"

type ManualCheck struct {
	code           string
	title          string
	evidence       string
	recommendation string
}

func (m ManualCheck) Code() string  { return m.code }
func (m ManualCheck) Title() string { return m.title }

func (m ManualCheck) Scan(ctx audit.Context) audit.Result {
	return audit.NewResult(m.code, m.title, audit.StatusManual, m.evidence, m.recommendation)
}

func (m ManualCheck) Fix(ctx audit.Context) audit.FixResult {
	return audit.NoFix("manual check; no automated fix")
}

func newManualCheck(code, title, evidence, recommendation string) ManualCheck {
	return ManualCheck{code: code, title: title, evidence: evidence, recommendation: recommendation}
}

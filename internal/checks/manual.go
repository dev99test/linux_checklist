package checks

import "linux_checklist/internal/model"

type ManualCheck struct {
	code           string
	title          string
	evidence       string
	recommendation string
}

func (m ManualCheck) Code() string  { return m.code }
func (m ManualCheck) Title() string { return m.title }

func (m ManualCheck) Scan(ctx model.Context) model.Result {
	return model.NewResult(m.code, m.title, model.StatusManual, m.evidence, m.recommendation, "manual")
}

func (m ManualCheck) Fix(ctx model.Context) model.FixResult {
	return model.FixNotSupported(m.code, "manual check; no automated fix")
}

func newManualCheck(code, title, evidence, recommendation string) ManualCheck {
	return ManualCheck{code: code, title: title, evidence: evidence, recommendation: recommendation}
}

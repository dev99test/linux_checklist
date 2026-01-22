package checks

import (
	"fmt"
	"strconv"

	"linux_checklist/internal/model"
	"linux_checklist/internal/platform"
)

type U03Check struct{}

func (c U03Check) Code() string  { return "U-03" }
func (c U03Check) Title() string { return "계정 잠금 임계값 설정" }

func (c U03Check) Scan(ctx model.Context) model.Result {
	if !platform.IsRoot() {
		return model.NewResult(c.Code(), c.Title(), model.StatusManual, "root 권한이 없어 PAM 설정을 확인할 수 없습니다.", "root 권한으로 /etc/pam.d/common-auth에서 pam_faillock 설정을 확인하십시오.", "auto")
	}
	content, err := platform.ReadFile("/etc/pam.d/common-auth")
	if err != nil {
		return model.NewResult(c.Code(), c.Title(), model.StatusManual, fmt.Sprintf("common-auth 읽기 실패: %v", err), "pam_faillock 설정을 확인하십시오.", "auto")
	}
	lines := platform.ParsePAMLines(content)
	entries := platform.FindPAMModule(lines, "pam_faillock")
	if len(entries) == 0 {
		return model.NewResult(c.Code(), c.Title(), model.StatusFail, "pam_faillock 모듈이 설정되어 있지 않습니다.", "pam_faillock deny 값을 5 이하로 설정하십시오.", "auto")
	}
	denyValue := -1
	for _, entry := range entries {
		if value, ok := entry.Args["deny"]; ok {
			parsed, _ := strconv.Atoi(value)
			if parsed > 0 {
				denyValue = parsed
			}
		}
	}
	if denyValue > 0 && denyValue <= 5 {
		return model.NewResult(c.Code(), c.Title(), model.StatusPass, fmt.Sprintf("pam_faillock deny=%d", denyValue), "현재 설정을 유지하십시오.", "auto")
	}
	return model.NewResult(c.Code(), c.Title(), model.StatusFail, fmt.Sprintf("pam_faillock deny=%d", denyValue), "pam_faillock deny 값을 5 이하로 설정하십시오.", "auto")
}

func (c U03Check) Fix(ctx model.Context) model.FixResult {
	return model.FixNotSupported(c.Code(), "자동 조치는 제공되지 않습니다.")
}

func NewU03() model.Check {
	return U03Check{}
}

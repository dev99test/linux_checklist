package checks

import (
	"fmt"
	"strconv"

	"linux_checklist/internal/audit"
	"linux_checklist/internal/platform"
)

type U02Check struct{}

func (c U02Check) Code() string  { return "U-02" }
func (c U02Check) Title() string { return "패스워드 복잡성 설정" }

func (c U02Check) Scan(ctx audit.Context) audit.Result {
	if !platform.IsRoot() {
		return audit.NewResult(c.Code(), c.Title(), audit.StatusManual, "root 권한이 없어 PAM 설정을 확인할 수 없습니다.", "root 권한으로 /etc/pam.d/common-password에서 pam_pwquality 설정을 확인하십시오.")
	}
	content, err := platform.ReadFile("/etc/pam.d/common-password")
	if err != nil {
		return audit.NewResult(c.Code(), c.Title(), audit.StatusManual, fmt.Sprintf("common-password 읽기 실패: %v", err), "pam_pwquality 설정을 확인하십시오.")
	}
	lines := platform.ParsePAMLines(content)
	entries := platform.FindPAMModule(lines, "pam_pwquality")
	if len(entries) == 0 {
		return audit.NewResult(c.Code(), c.Title(), audit.StatusFail, "pam_pwquality 모듈이 설정되어 있지 않습니다.", "pam_pwquality를 설정하십시오 (minlen>=8, ucredit/lcredit/dcredit/ocredit 포함 권장).")
	}
	minLen := 0
	creditFound := false
	for _, entry := range entries {
		if value, ok := entry.Args["minlen"]; ok {
			parsed, _ := strconv.Atoi(value)
			if parsed > minLen {
				minLen = parsed
			}
		}
		if _, ok := entry.Args["ucredit"]; ok {
			creditFound = true
		}
		if _, ok := entry.Args["lcredit"]; ok {
			creditFound = true
		}
		if _, ok := entry.Args["dcredit"]; ok {
			creditFound = true
		}
		if _, ok := entry.Args["ocredit"]; ok {
			creditFound = true
		}
	}
	if minLen >= 8 && creditFound {
		return audit.NewResult(c.Code(), c.Title(), audit.StatusPass, fmt.Sprintf("pam_pwquality minlen=%d, credits 설정 확인", minLen), "현재 설정을 유지하십시오.")
	}
	return audit.NewResult(c.Code(), c.Title(), audit.StatusFail, fmt.Sprintf("pam_pwquality minlen=%d, credit옵션 존재=%t", minLen, creditFound), "minlen>=8 및 ucredit/lcredit/dcredit/ocredit 설정을 적용하십시오.")
}

func (c U02Check) Fix(ctx audit.Context) audit.FixResult {
	return audit.NoFix("자동 조치는 제공되지 않습니다.")
}

func NewU02() audit.Check {
	return U02Check{}
}

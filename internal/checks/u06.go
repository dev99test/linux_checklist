package checks

import (
	"fmt"
	"strings"

	"linux_checklist/internal/model"
	"linux_checklist/internal/platform"
)

type U06Check struct{}

func (c U06Check) Code() string  { return "U-06" }
func (c U06Check) Title() string { return "root 계정 su 제한" }

func (c U06Check) Scan(ctx model.Context) model.Result {
	if !platform.IsRoot() {
		return model.NewResult(c.Code(), c.Title(), model.StatusManual, "root 권한이 없어 /etc/pam.d/su 확인 불가", "root 권한으로 pam_wheel.so 설정 여부를 확인하십시오.", "auto")
	}
	content, err := platform.ReadFile("/etc/pam.d/su")
	if err != nil {
		return model.NewResult(c.Code(), c.Title(), model.StatusManual, fmt.Sprintf("/etc/pam.d/su 읽기 실패: %v", err), "pam_wheel.so 설정 여부를 확인하십시오.", "auto")
	}
	lines := platform.ParsePAMLines(content)
	entries := platform.FindPAMModule(lines, "pam_wheel")
	if len(entries) == 0 {
		return model.NewResult(c.Code(), c.Title(), model.StatusFail, "pam_wheel.so 설정이 없습니다.", "pam_wheel.so를 설정하고 허용 그룹을 제한하십시오.", "auto")
	}
	return model.NewResult(c.Code(), c.Title(), model.StatusPass, fmt.Sprintf("pam_wheel 설정 확인: %s", strings.TrimSpace(entries[0].Raw)), "현재 설정을 유지하십시오.", "auto")
}

func (c U06Check) Fix(ctx model.Context) model.FixResult {
	return model.FixNotSupported(c.Code(), "자동 조치는 제공되지 않습니다.")
}

func NewU06() model.Check {
	return U06Check{}
}

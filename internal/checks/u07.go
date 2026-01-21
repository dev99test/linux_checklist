package checks

import (
	"fmt"
	"strconv"

	"linux_checklist/internal/audit"
	"linux_checklist/internal/platform"
)

type U07Check struct{}

func (c U07Check) Code() string  { return "U-07" }
func (c U07Check) Title() string { return "패스워드 최소 길이 설정" }

func (c U07Check) Scan(ctx audit.Context) audit.Result {
	if !platform.IsRoot() {
		return audit.NewResult(c.Code(), c.Title(), audit.StatusManual, "root 권한이 없어 /etc/login.defs 확인 불가", "root 권한으로 PASS_MIN_LEN 값을 확인하십시오.")
	}
	content, err := platform.ReadFile("/etc/login.defs")
	if err != nil {
		return audit.NewResult(c.Code(), c.Title(), audit.StatusManual, fmt.Sprintf("/etc/login.defs 읽기 실패: %v", err), "PASS_MIN_LEN 값을 확인하십시오.")
	}
	values := platform.ParseLoginDefs(content)
	value, ok := values["PASS_MIN_LEN"]
	if !ok {
		return audit.NewResult(c.Code(), c.Title(), audit.StatusFail, "PASS_MIN_LEN 설정이 없습니다.", "PASS_MIN_LEN을 8 이상으로 설정하십시오.")
	}
	parsed, _ := strconv.Atoi(value)
	if parsed >= 8 {
		return audit.NewResult(c.Code(), c.Title(), audit.StatusPass, fmt.Sprintf("PASS_MIN_LEN=%d", parsed), "현재 설정을 유지하십시오.")
	}
	return audit.NewResult(c.Code(), c.Title(), audit.StatusFail, fmt.Sprintf("PASS_MIN_LEN=%d", parsed), "PASS_MIN_LEN을 8 이상으로 설정하십시오.")
}

func (c U07Check) Fix(ctx audit.Context) audit.FixResult {
	return audit.NoFix("자동 조치는 제공되지 않습니다.")
}

func NewU07() audit.Check {
	return U07Check{}
}

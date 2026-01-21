package checks

import (
	"fmt"
	"strconv"

	"linux_checklist/internal/audit"
	"linux_checklist/internal/platform"
)

type U08Check struct{}

func (c U08Check) Code() string  { return "U-08" }
func (c U08Check) Title() string { return "패스워드 최대 사용기간 설정" }

func (c U08Check) Scan(ctx audit.Context) audit.Result {
	if !platform.IsRoot() {
		return audit.NewResult(c.Code(), c.Title(), audit.StatusManual, "root 권한이 없어 /etc/login.defs 확인 불가", "PASS_MAX_DAYS 값을 확인하십시오.")
	}
	content, err := platform.ReadFile("/etc/login.defs")
	if err != nil {
		return audit.NewResult(c.Code(), c.Title(), audit.StatusManual, fmt.Sprintf("/etc/login.defs 읽기 실패: %v", err), "PASS_MAX_DAYS 값을 확인하십시오.")
	}
	values := platform.ParseLoginDefs(content)
	value, ok := values["PASS_MAX_DAYS"]
	if !ok {
		return audit.NewResult(c.Code(), c.Title(), audit.StatusFail, "PASS_MAX_DAYS 설정이 없습니다.", "PASS_MAX_DAYS를 90 이하로 설정하십시오.")
	}
	parsed, _ := strconv.Atoi(value)
	if parsed > 0 && parsed <= 90 {
		return audit.NewResult(c.Code(), c.Title(), audit.StatusPass, fmt.Sprintf("PASS_MAX_DAYS=%d", parsed), "현재 설정을 유지하십시오.")
	}
	return audit.NewResult(c.Code(), c.Title(), audit.StatusFail, fmt.Sprintf("PASS_MAX_DAYS=%d", parsed), "PASS_MAX_DAYS를 90 이하로 설정하십시오.")
}

func (c U08Check) Fix(ctx audit.Context) audit.FixResult {
	return audit.NoFix("자동 조치는 제공되지 않습니다.")
}

func NewU08() audit.Check {
	return U08Check{}
}

package checks

import (
	"fmt"
	"strconv"

	"linux_checklist/internal/model"
	"linux_checklist/internal/platform"
)

type U09Check struct{}

func (c U09Check) Code() string  { return "U-09" }
func (c U09Check) Title() string { return "패스워드 최소 사용기간 설정" }

func (c U09Check) Scan(ctx model.Context) model.Result {
	if !platform.IsRoot() {
		return model.NewResult(c.Code(), c.Title(), model.StatusManual, "root 권한이 없어 /etc/login.defs 확인 불가", "PASS_MIN_DAYS 값을 확인하십시오.", "auto")
	}
	content, err := platform.ReadFile("/etc/login.defs")
	if err != nil {
		return model.NewResult(c.Code(), c.Title(), model.StatusManual, fmt.Sprintf("/etc/login.defs 읽기 실패: %v", err), "PASS_MIN_DAYS 값을 확인하십시오.", "auto")
	}
	values := platform.ParseLoginDefs(content)
	value, ok := values["PASS_MIN_DAYS"]
	if !ok {
		return model.NewResult(c.Code(), c.Title(), model.StatusFail, "PASS_MIN_DAYS 설정이 없습니다.", "PASS_MIN_DAYS를 1 이상으로 설정하십시오.", "auto")
	}
	parsed, _ := strconv.Atoi(value)
	if parsed >= 1 {
		return model.NewResult(c.Code(), c.Title(), model.StatusPass, fmt.Sprintf("PASS_MIN_DAYS=%d", parsed), "현재 설정을 유지하십시오.", "auto")
	}
	return model.NewResult(c.Code(), c.Title(), model.StatusFail, fmt.Sprintf("PASS_MIN_DAYS=%d", parsed), "PASS_MIN_DAYS를 1 이상으로 설정하십시오.", "auto")
}

func (c U09Check) Fix(ctx model.Context) model.FixResult {
	return model.FixNotSupported(c.Code(), "자동 조치는 제공되지 않습니다.")
}

func NewU09() model.Check {
	return U09Check{}
}

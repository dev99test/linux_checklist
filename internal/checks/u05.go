package checks

import (
	"bufio"
	"fmt"
	"strings"

	"linux_checklist/internal/model"
	"linux_checklist/internal/platform"
)

type U05Check struct{}

func (c U05Check) Code() string  { return "U-05" }
func (c U05Check) Title() string { return "root 이외의 UID가 '0' 금지" }

func (c U05Check) Scan(ctx model.Context) model.Result {
	if !platform.IsRoot() {
		return model.NewResult(c.Code(), c.Title(), model.StatusManual, "root 권한이 없어 /etc/passwd 확인 불가", "root 권한으로 UID 0 계정을 확인하십시오.", "auto")
	}
	content, err := platform.ReadFile("/etc/passwd")
	if err != nil {
		return model.NewResult(c.Code(), c.Title(), model.StatusManual, fmt.Sprintf("/etc/passwd 읽기 실패: %v", err), "UID 0 계정을 확인하십시오.", "auto")
	}
	scanner := bufio.NewScanner(strings.NewReader(content))
	uid0 := []string{}
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Split(line, ":")
		if len(parts) > 2 && parts[2] == "0" {
			uid0 = append(uid0, parts[0])
		}
	}
	if len(uid0) == 1 && uid0[0] == "root" {
		return model.NewResult(c.Code(), c.Title(), model.StatusPass, "UID 0 계정은 root만 존재", "현재 설정을 유지하십시오.", "auto")
	}
	return model.NewResult(c.Code(), c.Title(), model.StatusFail, fmt.Sprintf("UID 0 계정: %v", uid0), "UID 0 계정은 root만 유지하십시오.", "auto")
}

func (c U05Check) Fix(ctx model.Context) model.FixResult {
	return model.FixNotSupported(c.Code(), "자동 조치는 제공되지 않습니다.")
}

func NewU05() model.Check {
	return U05Check{}
}

package checks

import (
	"fmt"
	"strings"

	"linux_checklist/internal/model"
	"linux_checklist/internal/platform"
)

type U01Check struct{}

func (c U01Check) Code() string  { return "U-01" }
func (c U01Check) Title() string { return "root 계정 원격 접속 제한" }

func (c U01Check) Scan(ctx model.Context) model.Result {
	if !platform.IsRoot() {
		return model.NewResult(c.Code(), c.Title(), model.StatusManual, "root 권한이 없어 sshd 설정을 확인할 수 없습니다.", "root 권한으로 /etc/ssh/sshd_config의 PermitRootLogin 값을 확인하십시오.", "auto")
	}
	content, err := platform.ReadFile("/etc/ssh/sshd_config")
	if err != nil {
		return model.NewResult(c.Code(), c.Title(), model.StatusManual, fmt.Sprintf("/etc/ssh/sshd_config 읽기 실패: %v", err), "sshd_config 파일에서 PermitRootLogin 값을 확인하십시오.", "auto")
	}
	cfg := platform.ParseSSHDConfig(content)
	value, ok := cfg["permitrootlogin"]
	if !ok {
		return model.NewResult(c.Code(), c.Title(), model.StatusFail, "PermitRootLogin 설정이 존재하지 않습니다.", "PermitRootLogin no로 설정하십시오.", "auto")
	}
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "no" || value == "prohibit-password" || value == "without-password" || value == "forced-commands-only" {
		return model.NewResult(c.Code(), c.Title(), model.StatusPass, fmt.Sprintf("PermitRootLogin=%s", value), "현재 설정을 유지하십시오.", "auto")
	}
	return model.NewResult(c.Code(), c.Title(), model.StatusFail, fmt.Sprintf("PermitRootLogin=%s", value), "PermitRootLogin no로 설정하십시오.", "auto")
}

func (c U01Check) Fix(ctx model.Context) model.FixResult {
	if !platform.IsRoot() {
		return model.FixNotApplied(c.Code(), "root 권한이 없어 변경할 수 없습니다.")
	}
	path := "/etc/ssh/sshd_config"
	content, err := platform.ReadFile(path)
	if err != nil {
		return model.FixError(c.Code(), fmt.Sprintf("sshd_config 읽기 실패: %v", err))
	}
	lines := strings.Split(content, "\n")
	updated := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToLower(trimmed), "permitrootlogin") {
			lines[i] = "PermitRootLogin no"
			updated = true
		}
	}
	if !updated {
		lines = append(lines, "PermitRootLogin no")
	}
	newContent := strings.Join(lines, "\n")
	if !ctx.Apply {
		return model.FixNotApplied(c.Code(), "dry-run: PermitRootLogin no 설정 예정")
	}
	if err := platform.WriteFile(path, []byte(newContent), 0o600); err != nil {
		return model.FixError(c.Code(), fmt.Sprintf("sshd_config 쓰기 실패: %v", err))
	}
	return model.FixApplied(c.Code(), "PermitRootLogin no 설정 완료")
}

func NewU01() model.Check {
	return U01Check{}
}

package checks

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"linux_checklist/internal/audit"
	"linux_checklist/internal/platform"
)

type U15Check struct{}

func (c U15Check) Code() string  { return "U-15" }
func (c U15Check) Title() string { return "Session Timeout 설정" }

func parseTMOUT(content string) (int, bool) {
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasPrefix(trimmed, "TMOUT=") {
			value := strings.TrimPrefix(trimmed, "TMOUT=")
			parsed, err := strconv.Atoi(strings.TrimSpace(value))
			if err == nil {
				return parsed, true
			}
		}
	}
	return 0, false
}

func (c U15Check) Scan(ctx audit.Context) audit.Result {
	if !platform.IsRoot() {
		return audit.NewResult(c.Code(), c.Title(), audit.StatusManual, "root 권한이 없어 TMOUT 설정 확인 불가", "root 권한으로 /etc/profile 및 /etc/profile.d/*.sh에서 TMOUT 값을 확인하십시오.")
	}
	paths := []string{"/etc/profile"}
	if files, _ := filepath.Glob("/etc/profile.d/*.sh"); len(files) > 0 {
		paths = append(paths, files...)
	}
	for _, path := range paths {
		content, err := platform.ReadFile(path)
		if err != nil {
			continue
		}
		if value, ok := parseTMOUT(content); ok {
			if value > 0 && value <= 600 {
				return audit.NewResult(c.Code(), c.Title(), audit.StatusPass, fmt.Sprintf("%s: TMOUT=%d", path, value), "현재 설정을 유지하십시오.")
			}
			return audit.NewResult(c.Code(), c.Title(), audit.StatusFail, fmt.Sprintf("%s: TMOUT=%d", path, value), "TMOUT을 600 이하로 설정하십시오.")
		}
	}
	return audit.NewResult(c.Code(), c.Title(), audit.StatusFail, "TMOUT 설정을 찾지 못했습니다.", "/etc/profile.d/에 TMOUT 설정을 추가하십시오.")
}

func (c U15Check) Fix(ctx audit.Context) audit.FixResult {
	if !platform.IsRoot() {
		return audit.NoFix("root 권한이 없어 변경할 수 없습니다.")
	}
	path := "/etc/profile.d/msip-timeout.sh"
	content := "TMOUT=600\nreadonly TMOUT\nexport TMOUT\n"
	if !ctx.Apply {
		return audit.NoFix("dry-run: /etc/profile.d/msip-timeout.sh에 TMOUT=600 설정 예정")
	}
	if err := platform.WriteFile(path, []byte(content), 0o644); err != nil {
		return audit.FixResult{Applied: false, Message: "TMOUT 설정 파일 쓰기 실패", Err: err}
	}
	return audit.AppliedFix("TMOUT 설정 적용 완료")
}

func NewU15() audit.Check {
	return U15Check{}
}

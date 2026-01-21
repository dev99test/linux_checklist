package checks

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"linux_checklist/internal/model"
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

func (c U15Check) Scan(ctx model.Context) model.Result {
	if !platform.IsRoot() {
		return model.NewResult(c.Code(), c.Title(), model.StatusManual, "root 권한이 없어 TMOUT 설정 확인 불가", "root 권한으로 /etc/profile 및 /etc/profile.d/*.sh에서 TMOUT 값을 확인하십시오.", "auto")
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
				return model.NewResult(c.Code(), c.Title(), model.StatusPass, fmt.Sprintf("%s: TMOUT=%d", path, value), "현재 설정을 유지하십시오.", "auto")
			}
			return model.NewResult(c.Code(), c.Title(), model.StatusFail, fmt.Sprintf("%s: TMOUT=%d", path, value), "TMOUT을 600 이하로 설정하십시오.", "auto")
		}
	}
	return model.NewResult(c.Code(), c.Title(), model.StatusFail, "TMOUT 설정을 찾지 못했습니다.", "/etc/profile.d/에 TMOUT 설정을 추가하십시오.", "auto")
}

func (c U15Check) Fix(ctx model.Context) model.FixResult {
	if !platform.IsRoot() {
		return model.FixNotApplied(c.Code(), "root 권한이 없어 변경할 수 없습니다.")
	}
	path := "/etc/profile.d/msip-timeout.sh"
	content := "TMOUT=600\nreadonly TMOUT\nexport TMOUT\n"
	if !ctx.Apply {
		return model.FixNotApplied(c.Code(), "dry-run: /etc/profile.d/msip-timeout.sh에 TMOUT=600 설정 예정")
	}
	if err := platform.WriteFile(path, []byte(content), 0o644); err != nil {
		return model.FixError(c.Code(), fmt.Sprintf("TMOUT 설정 파일 쓰기 실패: %v", err))
	}
	return model.FixApplied(c.Code(), "TMOUT 설정 적용 완료")
}

func NewU15() model.Check {
	return U15Check{}
}
